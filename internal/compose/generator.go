package compose

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/harsh/shipit/internal/utils"
	"go.uber.org/zap"
)

// Generator handles docker-compose.yml generation
type Generator struct {
	logger *zap.SugaredLogger
}

// NewGenerator creates a new compose generator
func NewGenerator(logger *zap.SugaredLogger) *Generator {
	return &Generator{
		logger: logger,
	}
}

// ServiceConfig represents a service configuration
type ServiceConfig struct {
	Name string
	Port int
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Enabled    bool
	DBName     string
	DBUser     string
	DBPassword string
}

// ComposeConfig represents the full compose configuration
type ComposeConfig struct {
	ProjectName string
	Frontend    *ServiceConfig
	Backend     *ServiceConfig
	Database    *DatabaseConfig
}

// Generate creates a docker-compose.yml file
func (g *Generator) Generate(workspacePath string, config *ComposeConfig) error {
	g.logger.Info("Generating docker-compose.yml", "workspace", workspacePath, "project", config.ProjectName)

	// Check for port conflicts before generating
	if err := g.checkPortConflicts(config); err != nil {
		return fmt.Errorf("port conflict detected: %w", err)
	}

	// Build compose content
	content := g.buildComposeFile(config)

	// Write to file
	composePath := filepath.Join(workspacePath, "docker-compose.yml")
	if err := os.WriteFile(composePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write docker-compose.yml: %w", err)
	}

	g.logger.Info("docker-compose.yml generated successfully", "path", composePath)
	return nil
}

// buildComposeFile constructs the docker-compose.yml content
func (g *Generator) buildComposeFile(config *ComposeConfig) string {
	var sb strings.Builder

	// Header
	sb.WriteString("version: \"3.8\"\n\n")
	sb.WriteString("services:\n")

	// Frontend service
	if config.Frontend != nil {
		g.addService(&sb, config.ProjectName, "frontend", config.Frontend.Port)
	}

	// Backend service
	if config.Backend != nil {
		g.addService(&sb, config.ProjectName, "backend", config.Backend.Port)

		// Add database dependency if enabled
		if config.Database != nil && config.Database.Enabled {
			// Add environment variables for database connection
			sb.WriteString("    environment:\n")
			sb.WriteString(fmt.Sprintf("      - DB_HOST=localhost\n"))
			sb.WriteString(fmt.Sprintf("      - DB_PORT=3306\n"))
			sb.WriteString(fmt.Sprintf("      - DB_NAME=%s\n", config.Database.DBName))
			sb.WriteString(fmt.Sprintf("      - DB_USER=%s\n", config.Database.DBUser))
			sb.WriteString(fmt.Sprintf("      - DB_PASSWORD=%s\n", config.Database.DBPassword))

			// Add Spring Boot specific environment variables (these override application.properties)
			sb.WriteString(fmt.Sprintf("      - SPRING_DATASOURCE_URL=jdbc:mysql://localhost:3306/%s?createDatabaseIfNotExist=true&useSSL=false&allowPublicKeyRetrieval=true\n", config.Database.DBName))
			sb.WriteString(fmt.Sprintf("      - SPRING_DATASOURCE_USERNAME=%s\n", config.Database.DBUser))
			sb.WriteString(fmt.Sprintf("      - SPRING_DATASOURCE_PASSWORD=%s\n", config.Database.DBPassword))
			sb.WriteString("      - SPRING_DATASOURCE_DRIVER_CLASS_NAME=com.mysql.cj.jdbc.Driver\n")
			sb.WriteString("      - SPRING_JPA_HIBERNATE_DDL_AUTO=update\n")
		}
	}

	// Note: Using network_mode: host on each service, so no separate networks section needed
	// Host mode allows containers to access localhost MySQL directly

	return sb.String()
}

// addService adds a service definition to the compose file
func (g *Generator) addService(sb *strings.Builder, projectName, serviceName string, port int) {
	containerName := fmt.Sprintf("%s_%s", projectName, serviceName)
	
	sb.WriteString(fmt.Sprintf("  %s:\n", serviceName))
	sb.WriteString(fmt.Sprintf("    build: ./%s\n", serviceName))
	sb.WriteString(fmt.Sprintf("    container_name: %s\n", containerName))
	sb.WriteString("    ports:\n")
	sb.WriteString(fmt.Sprintf("      - \"%d:%d\"\n", port, port))
	sb.WriteString("    restart: unless-stopped\n")
	sb.WriteString("    network_mode: host\n")
}

// GetComposeContent reads and returns the docker-compose.yml content
func (g *Generator) GetComposeContent(workspacePath string) (string, error) {
	composePath := filepath.Join(workspacePath, "docker-compose.yml")
	content, err := os.ReadFile(composePath)
	if err != nil {
		return "", fmt.Errorf("failed to read docker-compose.yml: %w", err)
	}
	return string(content), nil
}

// ValidateCompose checks if docker-compose.yml exists and is valid
func (g *Generator) ValidateCompose(workspacePath string) error {
	composePath := filepath.Join(workspacePath, "docker-compose.yml")

	if !utils.FileExists(composePath) {
		return fmt.Errorf("docker-compose.yml not found at %s", composePath)
	}

	// Basic validation - check if file is not empty
	content, err := os.ReadFile(composePath)
	if err != nil {
		return fmt.Errorf("failed to read docker-compose.yml: %w", err)
	}

	if len(content) == 0 {
		return fmt.Errorf("docker-compose.yml is empty")
	}

	return nil
}

// checkPortConflicts checks if any ports are already in use
func (g *Generator) checkPortConflicts(config *ComposeConfig) error {
	var conflicts []string

	// Check frontend port
	if config.Frontend != nil {
		if err := utils.CheckPortConflict(config.Frontend.Port, "frontend"); err != nil {
			conflicts = append(conflicts, err.Error())
			// Suggest alternative
			altPort, err := utils.SuggestAlternativePort(config.Frontend.Port)
			if err == nil {
				conflicts = append(conflicts, fmt.Sprintf("  💡 Suggestion: Use port %d for frontend instead", altPort))
			}
		}
	}

	// Check backend port
	if config.Backend != nil {
		if err := utils.CheckPortConflict(config.Backend.Port, "backend"); err != nil {
			conflicts = append(conflicts, err.Error())
			// Suggest alternative
			altPort, err := utils.SuggestAlternativePort(config.Backend.Port)
			if err == nil {
				conflicts = append(conflicts, fmt.Sprintf("  💡 Suggestion: Use port %d for backend instead", altPort))
			}
		}
	}

	if len(conflicts) > 0 {
		return fmt.Errorf("port conflicts detected:\n  - %s", strings.Join(conflicts, "\n  - "))
	}

	return nil
}

