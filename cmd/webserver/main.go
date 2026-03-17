package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/harsh/shipit/internal/compose"
	"github.com/harsh/shipit/internal/container"
	"github.com/harsh/shipit/internal/database"
	"github.com/harsh/shipit/internal/docker"
	"github.com/harsh/shipit/internal/nginx"
	"github.com/harsh/shipit/internal/repo"
	"github.com/harsh/shipit/internal/stack"
	"github.com/harsh/shipit/internal/utils"
)

type DeployRequest struct {
	ProjectName string           `json:"projectName"`
	Domain      string           `json:"domain"`
	Frontend    *ServiceConfig   `json:"frontend"`
	Backend     *ServiceConfig   `json:"backend"`
	Database    *DatabaseConfig  `json:"database"`
}

type ServiceConfig struct {
	Repo   string `json:"repo"`
	Branch string `json:"branch"` // Git branch to checkout (optional, defaults to main/master)
	Port   int    `json:"port"`
	Stack  string `json:"stack"`
}

type DatabaseConfig struct {
	Enabled    bool   `json:"enabled"`
	DBName     string `json:"dbName"`
	DBUser     string `json:"dbUser"`
	DBPassword string `json:"dbPassword"`
}

type DeployResponse struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message"`
	Steps   []StepResult           `json:"steps,omitempty"`
	Files   map[string]string      `json:"files,omitempty"`
	Error   string                 `json:"error,omitempty"`
}

type StepResult struct {
	Phase   string   `json:"phase"`
	Tasks   []string `json:"tasks"`
	Success bool     `json:"success"`
}

var (
	logger          = utils.InitLogger()
	repoManager     = repo.NewManager(logger)
	stackDetector   = stack.NewDetector(logger)
	dockerGenerator = docker.NewGenerator(logger)
)

// hasFailedStep checks if any step in the slice has failed
func hasFailedStep(steps []StepResult) bool {
	for _, step := range steps {
		if !step.Success {
			return true
		}
	}
	return false
}

func main() {
	// Get the web directory path
	webDir := "web"
	if len(os.Args) > 1 {
		webDir = os.Args[1]
	}

	// Get absolute path
	absPath, err := filepath.Abs(webDir)
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v", err)
	}

	// Check if directory exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		log.Fatalf("Web directory does not exist: %s", absPath)
	}

	// API endpoints
	http.HandleFunc("/api/deploy", handleDeploy)
	http.HandleFunc("/api/deploy/stream", handleDeployStream)
	http.HandleFunc("/api/health", handleHealth)

	// Static file server
	fs := http.FileServer(http.Dir(absPath))
	http.Handle("/", fs)

	port := "8888"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║              ShipIt Web Interface                           ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("🌐 Server running at: http://localhost:%s\n", port)
	fmt.Printf("📁 Serving files from: %s\n", absPath)
	fmt.Println("📡 API endpoints:")
	fmt.Println("   POST /api/deploy        - Run deployment test")
	fmt.Println("   POST /api/deploy/stream - Run deployment with live streaming")
	fmt.Println("   GET  /api/health        - Health check")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop the server")
	fmt.Println()

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func handleDeploy(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req DeployRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(DeployResponse{
			Success: false,
			Error:   fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	// Run deployment
	response := runDeployment(&req)
	json.NewEncoder(w).Encode(response)
}

func handleDeployStream(w http.ResponseWriter, r *http.Request) {
	// Enable CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Set headers for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req DeployRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendSSE(w, "error", fmt.Sprintf("Invalid request: %v", err))
		return
	}

	// Create a channel for streaming logs
	logChan := make(chan LogMessage, 100)

	// Run deployment in a goroutine
	go runDeploymentWithStreaming(&req, logChan)

	// Stream logs to client
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	for msg := range logChan {
		data, _ := json.Marshal(msg)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}
}

// LogMessage represents a log message to be streamed
type LogMessage struct {
	Type    string `json:"type"`    // "phase", "task", "file", "complete", "error"
	Phase   string `json:"phase,omitempty"`
	Task    string `json:"task,omitempty"`
	File    string `json:"file,omitempty"`
	Content string `json:"content,omitempty"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// sendSSE sends a Server-Sent Event
func sendSSE(w http.ResponseWriter, eventType string, data string) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, data)
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}

func runDeployment(req *DeployRequest) DeployResponse {
	steps := []StepResult{}
	files := make(map[string]string)

	// Create workspace
	workspace := filepath.Join("/tmp", "shipit-web", req.ProjectName)
	if err := os.RemoveAll(workspace); err != nil {
		return DeployResponse{
			Success: false,
			Error:   fmt.Sprintf("Failed to clean workspace: %v", err),
		}
	}
	if err := os.MkdirAll(workspace, 0755); err != nil {
		return DeployResponse{
			Success: false,
			Error:   fmt.Sprintf("Failed to create workspace: %v", err),
		}
	}

	// Phase 1-2: Configuration
	configStep := StepResult{
		Phase:   "Phase 1-2: Configuration Parsing & Validation",
		Tasks:   []string{},
		Success: true,
	}
	configStep.Tasks = append(configStep.Tasks, "✅ Parsed configuration")
	configStep.Tasks = append(configStep.Tasks, fmt.Sprintf("✅ Project: %s", req.ProjectName))
	configStep.Tasks = append(configStep.Tasks, fmt.Sprintf("✅ Domain: %s", req.Domain))
	steps = append(steps, configStep)

	// Process Frontend
	if req.Frontend != nil && req.Frontend.Repo != "" {
		frontendStep, frontendFiles := processService("frontend", req.Frontend, workspace, req.Domain)
		steps = append(steps, frontendStep...)
		for k, v := range frontendFiles {
			files[k] = v
		}

		// Check if frontend processing failed
		if hasFailedStep(frontendStep) {
			return DeployResponse{
				Success: false,
				Error:   "Frontend processing failed. Deployment aborted.",
				Steps:   steps,
				Files:   files,
			}
		}
	}

	// Process Backend
	if req.Backend != nil && req.Backend.Repo != "" {
		backendStep, backendFiles := processService("backend", req.Backend, workspace, req.Domain)
		steps = append(steps, backendStep...)
		for k, v := range backendFiles {
			files[k] = v
		}

		// Check if backend processing failed
		if hasFailedStep(backendStep) {
			return DeployResponse{
				Success: false,
				Error:   "Backend processing failed. Deployment aborted.",
				Steps:   steps,
				Files:   files,
			}
		}
	}

	// Phase 6: Docker Compose Generation
	composeStep := StepResult{
		Phase:   "Phase 6: Docker Compose Generation",
		Tasks:   []string{},
		Success: true,
	}

	logger := utils.GetLogger()
	composeGen := compose.NewGenerator(logger)

	// Build compose config
	composeConfig := &compose.ComposeConfig{
		ProjectName: req.ProjectName,
	}

	if req.Frontend != nil && req.Frontend.Repo != "" {
		composeConfig.Frontend = &compose.ServiceConfig{
			Name: "frontend",
			Port: req.Frontend.Port,
		}
	}

	if req.Backend != nil && req.Backend.Repo != "" {
		composeConfig.Backend = &compose.ServiceConfig{
			Name: "backend",
			Port: req.Backend.Port,
		}
	}

	if req.Database != nil && req.Database.Enabled {
		composeConfig.Database = &compose.DatabaseConfig{
			Enabled:    true,
			DBName:     req.Database.DBName,
			DBUser:     req.Database.DBUser,
			DBPassword: req.Database.DBPassword,
		}
	}

	composeStep.Tasks = append(composeStep.Tasks, "🔧 Generating docker-compose.yml")

	if err := composeGen.Generate(workspace, composeConfig); err != nil {
		composeStep.Tasks = append(composeStep.Tasks, fmt.Sprintf("❌ Failed to generate docker-compose.yml: %v", err))
		composeStep.Success = false
		steps = append(steps, composeStep)

		return DeployResponse{
			Success: false,
			Error:   "Docker Compose generation failed. Deployment aborted.",
			Steps:   steps,
			Files:   files,
		}
	} else {
		composeStep.Tasks = append(composeStep.Tasks, "✅ docker-compose.yml generated successfully")

		// Read and include compose file content
		if content, err := composeGen.GetComposeContent(workspace); err == nil {
			files["docker-compose.yml"] = content
			composeStep.Tasks = append(composeStep.Tasks, fmt.Sprintf("📄 Saved to: %s/docker-compose.yml", workspace))
		}
	}

	steps = append(steps, composeStep)

	// Phase 7: MySQL Database Provisioning
	if req.Database != nil && req.Database.Enabled {
		dbStep := StepResult{
			Phase:   "Phase 7: MySQL Database Provisioning",
			Tasks:   []string{},
			Success: true,
		}

		dbStep.Tasks = append(dbStep.Tasks, fmt.Sprintf("🗄️  Provisioning database: %s", req.Database.DBName))

		// Create database provisioner
		// TODO: Get MySQL root credentials from environment or config
		dbProvisioner := database.NewProvisioner(
			logger,
			"localhost",
			3306,
			"root",
			os.Getenv("MYSQL_ROOT_PASSWORD"), // Get from environment
		)

		// Test MySQL connection first
		dbStep.Tasks = append(dbStep.Tasks, "🔌 Testing MySQL connection...")
		if err := dbProvisioner.TestConnection(); err != nil {
			dbStep.Tasks = append(dbStep.Tasks, fmt.Sprintf("❌ MySQL connection failed: %v", err))
			dbStep.Tasks = append(dbStep.Tasks, "💡 Make sure MySQL is running and MYSQL_ROOT_PASSWORD is set")
			dbStep.Success = false
			steps = append(steps, dbStep)

			return DeployResponse{
				Success: false,
				Error:   "MySQL connection failed. Deployment aborted.",
				Steps:   steps,
				Files:   files,
			}
		} else {
			dbStep.Tasks = append(dbStep.Tasks, "✅ MySQL connection successful")

			// Provision database
			dbConfig := &database.Config{
				DBName:     req.Database.DBName,
				DBUser:     req.Database.DBUser,
				DBPassword: req.Database.DBPassword,
			}

			if err := dbProvisioner.Provision(dbConfig); err != nil {
				dbStep.Tasks = append(dbStep.Tasks, fmt.Sprintf("❌ Database provisioning failed: %v", err))
				dbStep.Success = false
				steps = append(steps, dbStep)

				return DeployResponse{
					Success: false,
					Error:   "Database provisioning failed. Deployment aborted.",
					Steps:   steps,
					Files:   files,
				}
			} else {
				dbStep.Tasks = append(dbStep.Tasks, fmt.Sprintf("✅ Database '%s' ready", req.Database.DBName))
				dbStep.Tasks = append(dbStep.Tasks, fmt.Sprintf("✅ User '%s' configured with full privileges", req.Database.DBUser))
				dbStep.Tasks = append(dbStep.Tasks, "✅ Connection validated successfully")

				// Get database info
				if info, err := dbProvisioner.GetDatabaseInfo(req.Database.DBName); err == nil {
					if tableCount, ok := info["table_count"].(int); ok {
						dbStep.Tasks = append(dbStep.Tasks, fmt.Sprintf("📊 Tables: %d", tableCount))
					}
				}
			}

			steps = append(steps, dbStep)
		}
	}

	// Phase 8: Container Deployment
	deployStep := StepResult{
		Phase:   "Phase 8: Container Deployment",
		Tasks:   []string{},
		Success: true,
	}

	deployStep.Tasks = append(deployStep.Tasks, "🐳 Validating Docker installation...")

	deployer := container.NewDeployer(logger)

	// Validate Docker installation
	if err := deployer.ValidateDockerInstallation(); err != nil {
		deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("❌ Docker validation failed: %v", err))
		deployStep.Tasks = append(deployStep.Tasks, "💡 Make sure Docker and Docker Compose are installed")
		deployStep.Success = false
		steps = append(steps, deployStep)

		return DeployResponse{
			Success: false,
			Error:   "Docker validation failed. Deployment aborted.",
			Steps:   steps,
			Files:   files,
		}
	} else {
		deployStep.Tasks = append(deployStep.Tasks, "✅ Docker installation validated")

		// Build and deploy containers
		deployStep.Tasks = append(deployStep.Tasks, "🔨 Building Docker images...")
		deployStep.Tasks = append(deployStep.Tasks, "⚠️  This may take several minutes on first build...")

		status, err := deployer.BuildAndDeploy(workspace)
		if err != nil {
			deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("❌ Deployment failed: %v", err))
			deployStep.Success = false
			if status != nil {
				for _, errMsg := range status.Errors {
					deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("   • %s", errMsg))
				}
			}
		} else {
			deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("✅ Images built successfully (%.1fs)", status.BuildTime.Seconds()))
			deployStep.Tasks = append(deployStep.Tasks, "🚀 Starting containers...")
			deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("✅ Containers deployed successfully (%.1fs)", status.DeployTime.Seconds()))

			// Add service URLs
			if req.Frontend != nil && req.Frontend.Repo != "" {
				url := deployer.GetServiceURL("frontend", req.Frontend.Port, false)
				deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("🌐 Frontend: %s", url))
			}
			if req.Backend != nil && req.Backend.Repo != "" {
				url := deployer.GetServiceURL("backend", req.Backend.Port, false)
				deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("🌐 Backend: %s", url))
			}

			// Wait for containers to be healthy
			deployStep.Tasks = append(deployStep.Tasks, "⏳ Waiting for containers to be ready...")
			if err := deployer.WaitForHealthy(workspace, 30*time.Second); err != nil {
				deployStep.Tasks = append(deployStep.Tasks, fmt.Sprintf("⚠️  Health check timeout: %v", err))
			} else {
				deployStep.Tasks = append(deployStep.Tasks, "✅ All containers are running")
			}
		}

		steps = append(steps, deployStep)
	}

	// Phase 9: NGINX Reverse Proxy Configuration
	nginxStep := StepResult{
		Phase:   "Phase 9: NGINX Reverse Proxy Configuration",
		Tasks:   []string{},
		Success: true,
	}

	nginxStep.Tasks = append(nginxStep.Tasks, "🌐 Configuring NGINX reverse proxy...")

	nginxGen := nginx.NewGenerator(logger)

	// Check if NGINX is installed
	if !nginxGen.IsNginxInstalled() {
		nginxStep.Tasks = append(nginxStep.Tasks, "⚠️  NGINX is not installed, skipping reverse proxy configuration")
		nginxStep.Tasks = append(nginxStep.Tasks, "💡 Install NGINX to enable domain-based routing")
		nginxStep.Success = true // Not a failure, just skipped
		steps = append(steps, nginxStep)
	} else {
		nginxStep.Tasks = append(nginxStep.Tasks, "✅ NGINX installation detected")

		// Check if domain config already exists
		if nginxGen.ConfigExists(req.Domain) {
			nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("⚠️  NGINX config already exists for domain: %s", req.Domain))
			nginxStep.Tasks = append(nginxStep.Tasks, "💡 Remove existing config or use a different domain")
			nginxStep.Success = false
		} else {
			// Prepare NGINX config
			nginxConfig := &nginx.Config{
				Domain:       req.Domain,
				FrontendPort: 3000,
				BackendPort:  8080,
				HasFrontend:  req.Frontend != nil && req.Frontend.Repo != "",
				HasBackend:   req.Backend != nil && req.Backend.Repo != "",
				UseHTTPS:     false,
			}

			// Override ports if specified
			if req.Frontend != nil && req.Frontend.Port > 0 {
				nginxConfig.FrontendPort = req.Frontend.Port
			}
			if req.Backend != nil && req.Backend.Port > 0 {
				nginxConfig.BackendPort = req.Backend.Port
			}

			// Generate config content
			configContent, err := nginxGen.Generate(nginxConfig)
			if err != nil {
				nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("❌ Failed to generate NGINX config: %v", err))
				nginxStep.Success = false
			} else {
				nginxStep.Tasks = append(nginxStep.Tasks, "✅ NGINX configuration generated")

				// Save config to workspace (for preview)
				workspaceNginxPath := filepath.Join(workspace, fmt.Sprintf("%s.conf", req.Domain))
				if err := os.WriteFile(workspaceNginxPath, []byte(configContent), 0644); err != nil {
					nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("⚠️  Failed to save config to workspace: %v", err))
				} else {
					nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("📄 Config saved to: %s", workspaceNginxPath))
					files[fmt.Sprintf("%s.conf", req.Domain)] = configContent
				}

				// Display routing information
				nginxStep.Tasks = append(nginxStep.Tasks, "")
				nginxStep.Tasks = append(nginxStep.Tasks, "📋 NGINX Routing Configuration:")
				nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("   Domain: %s", req.Domain))
				if nginxConfig.HasFrontend {
					nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("   / → http://localhost:%d (Frontend)", nginxConfig.FrontendPort))
				}
				if nginxConfig.HasBackend {
					nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("   /api → http://localhost:%d (Backend)", nginxConfig.BackendPort))
				}
				nginxStep.Tasks = append(nginxStep.Tasks, "")

				// Note: We don't actually deploy to /etc/nginx in the web UI
				// This would require sudo permissions
				nginxStep.Tasks = append(nginxStep.Tasks, "💡 To deploy this configuration to NGINX:")
				nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("   sudo cp %s /etc/nginx/sites-available/%s.conf", workspaceNginxPath, req.Domain))
				nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("   sudo ln -s /etc/nginx/sites-available/%s.conf /etc/nginx/sites-enabled/", req.Domain))
				nginxStep.Tasks = append(nginxStep.Tasks, "   sudo nginx -t")
				nginxStep.Tasks = append(nginxStep.Tasks, "   sudo systemctl reload nginx")
				nginxStep.Tasks = append(nginxStep.Tasks, "")
				nginxStep.Tasks = append(nginxStep.Tasks, fmt.Sprintf("✅ After deployment, access your app at: http://%s", req.Domain))
			}
		}

		steps = append(steps, nginxStep)
	}

	return DeployResponse{
		Success: true,
		Message: fmt.Sprintf("Deployment completed successfully! Access at: http://%s", req.Domain),
		Steps:   steps,
		Files:   files,
	}
}

// runDeploymentWithStreaming runs deployment and streams logs in real-time
func runDeploymentWithStreaming(req *DeployRequest, logChan chan LogMessage) {
	defer close(logChan)

	// Create workspace
	workspace := filepath.Join("/tmp", "shipit-web", req.ProjectName)
	if err := os.RemoveAll(workspace); err != nil {
		logChan <- LogMessage{
			Type:    "error",
			Error:   fmt.Sprintf("Failed to clean workspace: %v", err),
			Success: false,
		}
		return
	}
	if err := os.MkdirAll(workspace, 0755); err != nil {
		logChan <- LogMessage{
			Type:    "error",
			Error:   fmt.Sprintf("Failed to create workspace: %v", err),
			Success: false,
		}
		return
	}

	// Phase 1-2: Configuration
	logChan <- LogMessage{Type: "phase", Phase: "Phase 1-2: Configuration Parsing & Validation", Success: true}
	logChan <- LogMessage{Type: "task", Task: "✅ Parsed configuration", Success: true}
	logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Project: %s", req.ProjectName), Success: true}
	logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Domain: %s", req.Domain), Success: true}

	// Process Frontend
	if req.Frontend != nil && req.Frontend.Repo != "" {
		if !processServiceStreaming("frontend", req.Frontend, workspace, req.Domain, logChan) {
			logChan <- LogMessage{Type: "error", Error: "Frontend processing failed. Deployment aborted.", Success: false}
			return
		}
	}

	// Process Backend
	if req.Backend != nil && req.Backend.Repo != "" {
		if !processServiceStreaming("backend", req.Backend, workspace, req.Domain, logChan) {
			logChan <- LogMessage{Type: "error", Error: "Backend processing failed. Deployment aborted.", Success: false}
			return
		}
	}

	// Phase 6: Docker Compose Generation
	logChan <- LogMessage{Type: "phase", Phase: "Phase 6: Docker Compose Generation", Success: true}
	logChan <- LogMessage{Type: "task", Task: "🔧 Generating docker-compose.yml", Success: true}

	logger := utils.GetLogger()
	composeGen := compose.NewGenerator(logger)

	// Build compose config
	composeConfig := &compose.ComposeConfig{
		ProjectName: req.ProjectName,
	}

	if req.Frontend != nil && req.Frontend.Repo != "" {
		composeConfig.Frontend = &compose.ServiceConfig{
			Name: "frontend",
			Port: req.Frontend.Port,
		}
	}

	if req.Backend != nil && req.Backend.Repo != "" {
		composeConfig.Backend = &compose.ServiceConfig{
			Name: "backend",
			Port: req.Backend.Port,
		}
	}

	if req.Database != nil && req.Database.Enabled {
		composeConfig.Database = &compose.DatabaseConfig{
			Enabled:    true,
			DBName:     req.Database.DBName,
			DBUser:     req.Database.DBUser,
			DBPassword: req.Database.DBPassword,
		}
	}

	if err := composeGen.Generate(workspace, composeConfig); err != nil {
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Failed to generate docker-compose.yml: %v", err), Success: false}
		logChan <- LogMessage{Type: "error", Error: "Docker Compose generation failed. Deployment aborted.", Success: false}
		return
	}

	logChan <- LogMessage{Type: "task", Task: "✅ docker-compose.yml generated successfully", Success: true}

	// Read and send compose file content
	if content, err := composeGen.GetComposeContent(workspace); err == nil {
		logChan <- LogMessage{Type: "file", File: "docker-compose.yml", Content: content, Success: true}
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("📄 Saved to: %s/docker-compose.yml", workspace), Success: true}
	}

	// Phase 7: MySQL Database Provisioning
	if req.Database != nil && req.Database.Enabled {
		logChan <- LogMessage{Type: "phase", Phase: "Phase 7: MySQL Database Provisioning", Success: true}
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("🗄️  Provisioning database: %s", req.Database.DBName), Success: true}

		dbProvisioner := database.NewProvisioner(
			logger,
			"localhost",
			3306,
			"root",
			os.Getenv("MYSQL_ROOT_PASSWORD"),
		)

		logChan <- LogMessage{Type: "task", Task: "🔌 Testing MySQL connection...", Success: true}
		if err := dbProvisioner.TestConnection(); err != nil {
			logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ MySQL connection failed: %v", err), Success: false}
			logChan <- LogMessage{Type: "task", Task: "💡 Make sure MySQL is running and MYSQL_ROOT_PASSWORD is set", Success: false}
			logChan <- LogMessage{Type: "error", Error: "MySQL connection failed. Deployment aborted.", Success: false}
			return
		}

		logChan <- LogMessage{Type: "task", Task: "✅ MySQL connection successful", Success: true}

		dbConfig := &database.Config{
			DBName:     req.Database.DBName,
			DBUser:     req.Database.DBUser,
			DBPassword: req.Database.DBPassword,
		}

		if err := dbProvisioner.Provision(dbConfig); err != nil {
			logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Database provisioning failed: %v", err), Success: false}
			logChan <- LogMessage{Type: "error", Error: "Database provisioning failed. Deployment aborted.", Success: false}
			return
		}

		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Database '%s' ready", req.Database.DBName), Success: true}
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ User '%s' configured with full privileges", req.Database.DBUser), Success: true}
	}

	// Phase 8: Container Deployment
	logChan <- LogMessage{Type: "phase", Phase: "Phase 8: Container Deployment", Success: true}
	logChan <- LogMessage{Type: "task", Task: "🐳 Validating Docker installation...", Success: true}

	deployer := container.NewDeployer(logger)

	// Validate Docker installation
	if err := deployer.ValidateDockerInstallation(); err != nil {
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Docker validation failed: %v", err), Success: false}
		logChan <- LogMessage{Type: "task", Task: "💡 Make sure Docker and Docker Compose are installed", Success: false}
		logChan <- LogMessage{Type: "error", Error: "Docker validation failed. Deployment aborted.", Success: false}
		return
	}

	logChan <- LogMessage{Type: "task", Task: "✅ Docker installation validated", Success: true}

	// Build and deploy containers
	logChan <- LogMessage{Type: "task", Task: "🔨 Building Docker images...", Success: true}
	logChan <- LogMessage{Type: "task", Task: "⚠️  This may take several minutes on first build...", Success: true}

	status, err := deployer.BuildAndDeploy(workspace)
	if err != nil {
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Deployment failed: %v", err), Success: false}
		logChan <- LogMessage{Type: "error", Error: fmt.Sprintf("Container deployment failed: %v", err), Success: false}
		return
	}

	logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Images built successfully (%.1fs)", status.BuildTime.Seconds()), Success: true}
	logChan <- LogMessage{Type: "task", Task: "🚀 Starting containers...", Success: true}
	logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Containers deployed successfully (%.1fs)", status.DeployTime.Seconds()), Success: true}

	// Add service URLs
	if req.Frontend != nil && req.Frontend.Repo != "" {
		url := deployer.GetServiceURL("frontend", req.Frontend.Port, false)
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("🌐 Frontend: %s", url), Success: true}
	}
	if req.Backend != nil && req.Backend.Repo != "" {
		url := deployer.GetServiceURL("backend", req.Backend.Port, false)
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("🌐 Backend: %s", url), Success: true}
	}

	// Wait for containers to be healthy
	logChan <- LogMessage{Type: "task", Task: "⏳ Waiting for containers to be ready...", Success: true}
	if err := deployer.WaitForHealthy(workspace, 30*time.Second); err != nil {
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("⚠️  Health check timeout: %v", err), Success: true}
	} else {
		logChan <- LogMessage{Type: "task", Task: "✅ All containers are running", Success: true}
	}

	// Deployment complete
	logChan <- LogMessage{
		Type:    "complete",
		Task:    fmt.Sprintf("✅ Deployment completed successfully! Access at: http://%s", req.Domain),
		Success: true,
	}
}

func processService(name string, svc *ServiceConfig, workspace string, domain string) ([]StepResult, map[string]string) {
	steps := []StepResult{}
	files := make(map[string]string)
	serviceDir := filepath.Join(workspace, name)

	// Phase 3: Repository Management
	repoStep := StepResult{
		Phase:   fmt.Sprintf("Phase 3: Repository Management (%s)", name),
		Tasks:   []string{},
		Success: true,
	}

	repoStep.Tasks = append(repoStep.Tasks, fmt.Sprintf("🔄 Cloning: %s", svc.Repo))

	if err := repoManager.CloneRepository(svc.Repo, serviceDir); err != nil {
		errorMsg := fmt.Sprintf("❌ Clone failed: %v", err)

		// Add helpful hints based on error type
		errStr := err.Error()
		if contains(errStr, "Permission denied") || contains(errStr, "publickey") {
			errorMsg += "\n   💡 SSH authentication failed. Please check:"
			errorMsg += "\n      • SSH keys are set up: ls ~/.ssh/id_rsa"
			errorMsg += "\n      • Public key added to Bitbucket/GitHub"
			errorMsg += "\n      • Host in known_hosts: ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts"
			errorMsg += "\n      • Test: ssh -T git@bitbucket.org"
			errorMsg += "\n   📖 See PRIVATE_REPO_SETUP.md for detailed setup"
		} else if contains(errStr, "Authentication failed") {
			errorMsg += "\n   💡 HTTPS authentication failed. Try:"
			errorMsg += "\n      • Use SSH URL instead: git@bitbucket.org:org/repo.git"
			errorMsg += "\n      • Or set up Git credential helper"
			errorMsg += "\n   📖 See PRIVATE_REPO_SETUP.md for help"
		} else if contains(errStr, "Repository not found") || contains(errStr, "not found") {
			errorMsg += "\n   💡 Repository not found. Check:"
			errorMsg += "\n      • URL is correct"
			errorMsg += "\n      • You have access to this repository"
			errorMsg += "\n      • Repository exists and is not deleted"
		} else if contains(errStr, "Host key verification failed") {
			errorMsg += "\n   💡 Host not in known_hosts. Run:"
			errorMsg += "\n      ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts"
		}

		repoStep.Tasks = append(repoStep.Tasks, errorMsg)
		repoStep.Success = false
		steps = append(steps, repoStep)
		return steps, files
	}

	repoStep.Tasks = append(repoStep.Tasks, fmt.Sprintf("✅ Cloned to: %s", serviceDir))

	// Checkout specific branch if specified
	if svc.Branch != "" {
		repoStep.Tasks = append(repoStep.Tasks, fmt.Sprintf("🔀 Checking out branch: %s", svc.Branch))
		if err := repoManager.CheckoutBranch(serviceDir, svc.Branch); err != nil {
			errorMsg := fmt.Sprintf("❌ Branch checkout failed: %v", err)
			errorMsg += fmt.Sprintf("\n   💡 Make sure branch '%s' exists in the repository", svc.Branch)
			repoStep.Tasks = append(repoStep.Tasks, errorMsg)
			repoStep.Success = false
			steps = append(steps, repoStep)
			return steps, files
		}
		repoStep.Tasks = append(repoStep.Tasks, fmt.Sprintf("✅ Checked out branch: %s", svc.Branch))
	}

	steps = append(steps, repoStep)

	// Phase 4: Stack Detection
	stackStep := StepResult{
		Phase:   fmt.Sprintf("Phase 4: Stack Detection (%s)", name),
		Tasks:   []string{},
		Success: true,
	}

	var detectedStack stack.Stack
	if svc.Stack == "auto" {
		result, err := stackDetector.Detect(serviceDir)
		if err != nil {
			stackStep.Tasks = append(stackStep.Tasks, fmt.Sprintf("❌ Detection failed: %v", err))
			stackStep.Success = false
			steps = append(steps, stackStep)
			return steps, files
		}
		detectedStack = result.Stack
		stackStep.Tasks = append(stackStep.Tasks, fmt.Sprintf("✅ Auto-detected: %s", detectedStack))
	} else {
		detectedStack = stack.Stack(svc.Stack)
		stackStep.Tasks = append(stackStep.Tasks, fmt.Sprintf("✅ Using specified stack: %s", detectedStack))
	}
	steps = append(steps, stackStep)

	// Phase 5: Dockerfile Generation
	dockerStep := StepResult{
		Phase:   fmt.Sprintf("Phase 5: Dockerfile Generation (%s)", name),
		Tasks:   []string{},
		Success: true,
	}

	opts := &docker.GenerateOptions{
		Port: svc.Port,
		Path: serviceDir,
	}

	if err := dockerGenerator.Generate(serviceDir, detectedStack, opts); err != nil {
		dockerStep.Tasks = append(dockerStep.Tasks, fmt.Sprintf("❌ Generation failed: %v", err))
		dockerStep.Success = false
		steps = append(steps, dockerStep)
		return steps, files
	}

	dockerfilePath := filepath.Join(serviceDir, "Dockerfile")
	dockerStep.Tasks = append(dockerStep.Tasks, fmt.Sprintf("✅ Generated: %s", dockerfilePath))

	// Read Dockerfile content
	if content, err := utils.ReadFile(dockerfilePath); err == nil {
		files[fmt.Sprintf("%s/Dockerfile", name)] = content
		dockerStep.Tasks = append(dockerStep.Tasks, "✅ Dockerfile content captured")
	}

	steps = append(steps, dockerStep)

	// Phase 5.5: Vite Configuration Update (for frontend only)
	if name == "frontend" && domain != "" {
		viteStep := StepResult{
			Phase:   "Phase 5.5: Vite Configuration Update",
			Tasks:   []string{},
			Success: true,
		}

		logger := utils.GetLogger()
		viteUpdater := docker.NewViteConfigUpdater(logger)

		if viteUpdater.IsViteProject(serviceDir) {
			viteStep.Tasks = append(viteStep.Tasks, "🔍 Detected Vite project")

			if err := viteUpdater.AddAllowedHost(serviceDir, domain); err != nil {
				viteStep.Tasks = append(viteStep.Tasks, fmt.Sprintf("⚠️  Failed to update Vite config: %v", err))
				viteStep.Tasks = append(viteStep.Tasks, fmt.Sprintf("💡 Manually add '%s' to allowedHosts in vite.config", domain))
			} else {
				viteStep.Tasks = append(viteStep.Tasks, fmt.Sprintf("✅ Added '%s' to allowedHosts", domain))
				viteStep.Tasks = append(viteStep.Tasks, "✅ Vite will accept requests from custom domain")
			}
		} else {
			viteStep.Tasks = append(viteStep.Tasks, "ℹ️  Not a Vite project, skipping")
		}

		steps = append(steps, viteStep)
	}

	return steps, files
}

// processServiceStreaming processes a service and streams logs in real-time
func processServiceStreaming(name string, svc *ServiceConfig, workspace string, domain string, logChan chan LogMessage) bool {
	serviceDir := filepath.Join(workspace, name)

	// Phase 3: Repository Management
	logChan <- LogMessage{Type: "phase", Phase: fmt.Sprintf("Phase 3: Repository Management (%s)", name), Success: true}
	logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("🔄 Cloning: %s", svc.Repo), Success: true}

	if err := repoManager.CloneRepository(svc.Repo, serviceDir); err != nil {
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Clone failed: %v", err), Success: false}
		return false
	}

	logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Cloned to: %s", serviceDir), Success: true}

	// Checkout specific branch if specified
	if svc.Branch != "" {
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("🔀 Checking out branch: %s", svc.Branch), Success: true}
		if err := repoManager.CheckoutBranch(serviceDir, svc.Branch); err != nil {
			logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Branch checkout failed: %v", err), Success: false}
			return false
		}
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Checked out branch: %s", svc.Branch), Success: true}
	}

	// Phase 4: Stack Detection
	logChan <- LogMessage{Type: "phase", Phase: fmt.Sprintf("Phase 4: Stack Detection (%s)", name), Success: true}
	logChan <- LogMessage{Type: "task", Task: "🔍 Analyzing project structure...", Success: true}

	var detectedStack stack.Stack
	if svc.Stack == "auto" {
		result, err := stackDetector.Detect(serviceDir)
		if err != nil {
			logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Stack detection failed: %v", err), Success: false}
			return false
		}
		detectedStack = result.Stack
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Auto-detected: %s", detectedStack), Success: true}
	} else {
		detectedStack = stack.Stack(svc.Stack)
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Using specified stack: %s", detectedStack), Success: true}
	}

	// Phase 5: Dockerfile Generation
	logChan <- LogMessage{Type: "phase", Phase: fmt.Sprintf("Phase 5: Dockerfile Generation (%s)", name), Success: true}
	logChan <- LogMessage{Type: "task", Task: "🐳 Generating Dockerfile...", Success: true}

	opts := &docker.GenerateOptions{
		Port: svc.Port,
		Path: serviceDir,
	}

	if err := dockerGenerator.Generate(serviceDir, detectedStack, opts); err != nil {
		logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("❌ Generation failed: %v", err), Success: false}
		return false
	}

	logChan <- LogMessage{Type: "task", Task: "✅ Dockerfile generated successfully", Success: true}

	// Read and send Dockerfile content
	dockerfilePath := filepath.Join(serviceDir, "Dockerfile")
	if content, err := os.ReadFile(dockerfilePath); err == nil {
		logChan <- LogMessage{Type: "file", File: fmt.Sprintf("%s/Dockerfile", name), Content: string(content), Success: true}
		logChan <- LogMessage{Type: "task", Task: "✅ Dockerfile content captured", Success: true}
	}

	// Phase 5.5: Vite Configuration Update (for frontend only)
	if name == "frontend" && domain != "" {
		logChan <- LogMessage{Type: "phase", Phase: "Phase 5.5: Vite Configuration Update", Success: true}

		logger := utils.GetLogger()
		viteUpdater := docker.NewViteConfigUpdater(logger)

		if viteUpdater.IsViteProject(serviceDir) {
			logChan <- LogMessage{Type: "task", Task: "🔍 Detected Vite project", Success: true}

			if err := viteUpdater.AddAllowedHost(serviceDir, domain); err != nil {
				logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("⚠️  Failed to update Vite config: %v", err), Success: false}
				logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("💡 Manually add '%s' to allowedHosts in vite.config", domain), Success: true}
			} else {
				logChan <- LogMessage{Type: "task", Task: fmt.Sprintf("✅ Added '%s' to allowedHosts", domain), Success: true}
				logChan <- LogMessage{Type: "task", Task: "✅ Vite will accept requests from custom domain", Success: true}
			}
		} else {
			logChan <- LogMessage{Type: "task", Task: "ℹ️  Not a Vite project, skipping", Success: true}
		}
	}

	return true
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

