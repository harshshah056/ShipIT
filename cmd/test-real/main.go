package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/harsh/shipit/internal/config"
	"github.com/harsh/shipit/internal/docker"
	"github.com/harsh/shipit/internal/repo"
	"github.com/harsh/shipit/internal/stack"
	"github.com/harsh/shipit/internal/utils"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: ./test-real <config.yaml>")
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println("  ./test-real examples/fullstack.yaml")
		os.Exit(1)
	}

	configPath := os.Args[1]

	// Initialize logger
	logger := utils.InitLogger()

	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║         ShipIt - Real Repository Test                       ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Phase 1-2: Load and validate configuration
	fmt.Println("📋 PHASE 1-2: Configuration")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	cfg, err := config.ParseConfig(configPath)
	if err != nil {
		logger.Errorf("Failed to load config: %v", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Loaded configuration: %s\n", configPath)
	fmt.Printf("   Project: %s\n", cfg.ProjectName)
	fmt.Printf("   Domain: %s\n", cfg.Domain)
	fmt.Println()

	// Create workspace
	workspace := filepath.Join("/tmp", "shipit-test", cfg.ProjectName)
	if err := os.RemoveAll(workspace); err != nil {
		logger.Errorf("Failed to clean workspace: %v", err)
	}
	if err := os.MkdirAll(workspace, 0755); err != nil {
		logger.Errorf("Failed to create workspace: %v", err)
		os.Exit(1)
	}

	fmt.Printf("📁 Workspace: %s\n", workspace)
	fmt.Println()

	// Initialize managers
	repoManager := repo.NewManager(logger)
	stackDetector := stack.NewDetector(logger)
	dockerGenerator := docker.NewGenerator(logger)

	// Process Frontend
	if cfg.Frontend != nil {
		fmt.Println("🎨 FRONTEND SERVICE")
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		processService("frontend", cfg.Frontend.Repo, cfg.Frontend.Port, workspace, repoManager, stackDetector, dockerGenerator, logger)
		fmt.Println()
	}

	// Process Backend
	if cfg.Backend != nil {
		fmt.Println("⚙️  BACKEND SERVICE")
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		processService("backend", cfg.Backend.Repo, cfg.Backend.Port, workspace, repoManager, stackDetector, dockerGenerator, logger)
		fmt.Println()
	}

	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Test Complete! ✅                         ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("📁 Generated files are in: %s\n", workspace)
	fmt.Println("   Files will persist for inspection.")
	fmt.Println()
}

func processService(
	name string,
	repoURL string,
	port int,
	workspace string,
	repoManager *repo.Manager,
	stackDetector *stack.Detector,
	dockerGenerator *docker.Generator,
	logger interface{},
) {
	serviceDir := filepath.Join(workspace, name)

	// Phase 3: Clone repository
	fmt.Printf("📦 Cloning repository...\n")
	fmt.Printf("   URL: %s\n", repoURL)

	if err := repoManager.CloneRepository(repoURL, serviceDir); err != nil {
		fmt.Printf("❌ Clone failed: %v\n", err)
		return
	}

	fmt.Printf("✅ Repository cloned to: %s\n", serviceDir)
	fmt.Println()

	// Phase 4: Detect stack
	fmt.Printf("🔍 Detecting stack type...\n")

	result, err := stackDetector.Detect(serviceDir)
	if err != nil {
		fmt.Printf("❌ Detection failed: %v\n", err)
		return
	}

	fmt.Printf("✅ Detected stack: %s\n", result.Stack)
	fmt.Println()

	// Phase 5: Generate Dockerfile
	fmt.Printf("🐳 Generating Dockerfile...\n")

	opts := &docker.GenerateOptions{
		Port: port,
	}

	err = dockerGenerator.Generate(serviceDir, result.Stack, opts)
	if err != nil {
		fmt.Printf("❌ Generation failed: %v\n", err)
		return
	}

	dockerfilePath := filepath.Join(serviceDir, "Dockerfile")
	fmt.Printf("✅ Dockerfile generated: %s\n", dockerfilePath)
	fmt.Println()

	// Show Dockerfile content
	fmt.Println("📄 Dockerfile Content:")
	fmt.Println("┌─────────────────────────────────────────────────────────────┐")

	content, err := utils.ReadFile(dockerfilePath)
	if err == nil {
		fmt.Println(content)
	}

	fmt.Println("└─────────────────────────────────────────────────────────────┘")
}

