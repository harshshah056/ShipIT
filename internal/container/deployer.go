package container

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/harsh/shipit/internal/utils"
	"go.uber.org/zap"
)

// Deployer handles container deployment operations
type Deployer struct {
	logger *zap.SugaredLogger
}

// DeploymentStatus represents the status of a deployment
type DeploymentStatus struct {
	Success    bool
	Containers []ContainerInfo
	BuildTime  time.Duration
	DeployTime time.Duration
	Errors     []string
}

// ContainerInfo holds information about a container
type ContainerInfo struct {
	Name    string
	Status  string
	Image   string
	Ports   []string
	Running bool
}

// NewDeployer creates a new container deployer
func NewDeployer(logger *zap.SugaredLogger) *Deployer {
	return &Deployer{
		logger: logger,
	}
}

// Build builds Docker images using docker-compose
func (d *Deployer) Build(workspacePath string) error {
	d.logger.Info("Building Docker images", "workspace", workspacePath)

	composePath := filepath.Join(workspacePath, "docker-compose.yml")
	if !utils.FileExists(composePath) {
		return fmt.Errorf("docker-compose.yml not found in %s", workspacePath)
	}

	// Run docker-compose build
	result := utils.ExecCommandInDir(workspacePath, "docker", "compose", "build", "--no-cache")
	if result.Error != nil {
		return fmt.Errorf("docker compose build failed: %w\nStderr: %s", result.Error, result.Stderr)
	}

	d.logger.Info("Docker images built successfully")
	return nil
}

// Deploy starts containers using docker-compose up
func (d *Deployer) Deploy(workspacePath string) error {
	d.logger.Info("Deploying containers", "workspace", workspacePath)

	composePath := filepath.Join(workspacePath, "docker-compose.yml")
	if !utils.FileExists(composePath) {
		return fmt.Errorf("docker-compose.yml not found in %s", workspacePath)
	}

	// Run docker-compose up -d
	result := utils.ExecCommandInDir(workspacePath, "docker", "compose", "up", "-d")
	if result.Error != nil {
		return fmt.Errorf("docker compose up failed: %w\nStderr: %s", result.Error, result.Stderr)
	}

	d.logger.Info("Containers deployed successfully")
	return nil
}

// BuildAndDeploy builds and deploys containers in one operation
func (d *Deployer) BuildAndDeploy(workspacePath string) (*DeploymentStatus, error) {
	status := &DeploymentStatus{
		Success:    true,
		Containers: []ContainerInfo{},
		Errors:     []string{},
	}

	// Build images
	buildStart := time.Now()
	if err := d.Build(workspacePath); err != nil {
		status.Success = false
		status.Errors = append(status.Errors, fmt.Sprintf("Build failed: %v", err))
		return status, err
	}
	status.BuildTime = time.Since(buildStart)

	// Deploy containers
	deployStart := time.Now()
	if err := d.Deploy(workspacePath); err != nil {
		status.Success = false
		status.Errors = append(status.Errors, fmt.Sprintf("Deploy failed: %v", err))
		return status, err
	}
	status.DeployTime = time.Since(deployStart)

	// Get container status
	containers, err := d.GetContainerStatus(workspacePath)
	if err != nil {
		d.logger.Warn("Failed to get container status", "error", err)
	} else {
		status.Containers = containers
	}

	return status, nil
}

// Stop stops all containers
func (d *Deployer) Stop(workspacePath string) error {
	d.logger.Info("Stopping containers", "workspace", workspacePath)

	result := utils.ExecCommandInDir(workspacePath, "docker", "compose", "stop")
	if result.Error != nil {
		return fmt.Errorf("docker compose stop failed: %w\nStderr: %s", result.Error, result.Stderr)
	}

	d.logger.Info("Containers stopped successfully")
	return nil
}

// Down stops and removes containers
func (d *Deployer) Down(workspacePath string) error {
	d.logger.Info("Removing containers", "workspace", workspacePath)

	result := utils.ExecCommandInDir(workspacePath, "docker", "compose", "down")
	if result.Error != nil {
		return fmt.Errorf("docker compose down failed: %w\nStderr: %s", result.Error, result.Stderr)
	}

	d.logger.Info("Containers removed successfully")
	return nil
}

// GetContainerStatus retrieves status of all containers
func (d *Deployer) GetContainerStatus(workspacePath string) ([]ContainerInfo, error) {
	result := utils.ExecCommandInDir(workspacePath, "docker", "compose", "ps", "--format", "json")
	if result.Error != nil {
		return nil, fmt.Errorf("docker compose ps failed: %w", result.Error)
	}

	// Parse the output (simplified - in production you'd parse JSON properly)
	containers := []ContainerInfo{}
	
	// For now, just get basic status
	psResult := utils.ExecCommandInDir(workspacePath, "docker", "compose", "ps")
	if psResult.Error == nil {
		d.logger.Debug("Container status", "output", psResult.Stdout)
	}

	return containers, nil
}

// GetLogs retrieves logs from containers
func (d *Deployer) GetLogs(workspacePath string, serviceName string, tail int) (string, error) {
	args := []string{"compose", "logs"}
	if serviceName != "" {
		args = append(args, serviceName)
	}
	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}

	result := utils.ExecCommandInDir(workspacePath, "docker", args...)
	if result.Error != nil {
		return "", fmt.Errorf("docker compose logs failed: %w", result.Error)
	}

	return result.Stdout, nil
}

// Restart restarts containers
func (d *Deployer) Restart(workspacePath string) error {
	d.logger.Info("Restarting containers", "workspace", workspacePath)

	result := utils.ExecCommandInDir(workspacePath, "docker", "compose", "restart")
	if result.Error != nil {
		return fmt.Errorf("docker compose restart failed: %w\nStderr: %s", result.Error, result.Stderr)
	}

	d.logger.Info("Containers restarted successfully")
	return nil
}

// IsRunning checks if containers are running
func (d *Deployer) IsRunning(workspacePath string) (bool, error) {
	result := utils.ExecCommandInDir(workspacePath, "docker", "compose", "ps", "-q")
	if result.Error != nil {
		return false, result.Error
	}

	// If there's output, containers exist
	return strings.TrimSpace(result.Stdout) != "", nil
}

// ValidateDockerInstallation checks if Docker and Docker Compose are available
func (d *Deployer) ValidateDockerInstallation() error {
	// Check docker
	result := utils.ExecCommand("docker", "--version")
	if result.Error != nil {
		return fmt.Errorf("Docker is not installed or not in PATH: %w", result.Error)
	}

	// Check docker compose
	result = utils.ExecCommand("docker", "compose", "version")
	if result.Error != nil {
		return fmt.Errorf("Docker Compose is not installed or not available: %w", result.Error)
	}

	d.logger.Info("Docker installation validated", "docker", strings.TrimSpace(result.Stdout))
	return nil
}

// GetServiceURL returns the URL for a service
func (d *Deployer) GetServiceURL(serviceName string, port int, useHTTPS bool) string {
	protocol := "http"
	if useHTTPS {
		protocol = "https"
	}
	return fmt.Sprintf("%s://localhost:%d", protocol, port)
}

// WaitForHealthy waits for containers to become healthy
func (d *Deployer) WaitForHealthy(workspacePath string, timeout time.Duration) error {
	d.logger.Info("Waiting for containers to become healthy", "timeout", timeout)

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		running, err := d.IsRunning(workspacePath)
		if err != nil {
			return err
		}

		if running {
			d.logger.Info("Containers are running")
			return nil
		}

		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf("timeout waiting for containers to become healthy")
}

// GetProjectName extracts project name from docker-compose.yml
func (d *Deployer) GetProjectName(workspacePath string) (string, error) {
	// Extract from workspace path (last directory name)
	return filepath.Base(workspacePath), nil
}

