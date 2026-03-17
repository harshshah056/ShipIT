package remote

import (
	"bufio"
	"fmt"
	"io"

	"golang.org/x/crypto/ssh"
	"go.uber.org/zap"

	"github.com/harsh/shipit/internal/utils"
)

// Deployer handles remote command execution
type Deployer struct {
	client *ssh.Client
	logger *zap.SugaredLogger
}

// NewDeployer creates a new remote deployer
func NewDeployer(client *ssh.Client) *Deployer {
	return &Deployer{
		client: client,
		logger: utils.GetLogger(),
	}
}

// ExecuteCommand executes a command on the remote server and returns output
func (d *Deployer) ExecuteCommand(command string) (string, error) {
	d.logger.Info("🚀 Executing remote command", "command", command)

	// Create new session
	session, err := d.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	// Execute command and get combined output
	output, err := session.CombinedOutput(command)
	if err != nil {
		return string(output), fmt.Errorf("command failed: %w", err)
	}

	return string(output), nil
}

// ExecuteCommandWithStreaming executes a command and streams output in real-time
func (d *Deployer) ExecuteCommandWithStreaming(command string, outputCallback func(string)) error {
	d.logger.Info("🚀 Executing remote command with streaming", "command", command)

	// Create new session
	session, err := d.client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()

	// Get stdout and stderr pipes
	stdout, err := session.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	// Start the command
	if err := session.Start(command); err != nil {
		return fmt.Errorf("failed to start command: %w", err)
	}

	// Stream stdout
	go d.streamOutput(stdout, outputCallback, "stdout")

	// Stream stderr
	go d.streamOutput(stderr, outputCallback, "stderr")

	// Wait for command to complete
	if err := session.Wait(); err != nil {
		return fmt.Errorf("command failed: %w", err)
	}

	return nil
}

// streamOutput streams output from a reader to the callback
func (d *Deployer) streamOutput(reader io.Reader, callback func(string), source string) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if callback != nil {
			callback(line)
		}
	}
}

// CheckDocker verifies Docker is installed and running on remote server
func (d *Deployer) CheckDocker() error {
	d.logger.Info("🐳 Checking Docker on remote server")

	output, err := d.ExecuteCommand("docker --version")
	if err != nil {
		return fmt.Errorf("Docker not found on remote server: %w", err)
	}

	d.logger.Info("✅ Docker found", "version", output)
	return nil
}

// CheckDockerCompose verifies Docker Compose is installed
func (d *Deployer) CheckDockerCompose() error {
	d.logger.Info("🐳 Checking Docker Compose on remote server")

	output, err := d.ExecuteCommand("docker-compose --version")
	if err != nil {
		return fmt.Errorf("Docker Compose not found on remote server: %w", err)
	}

	d.logger.Info("✅ Docker Compose found", "version", output)
	return nil
}

// CreateDirectory creates a directory on the remote server
func (d *Deployer) CreateDirectory(path string) error {
	d.logger.Info("📁 Creating directory on remote server", "path", path)

	_, err := d.ExecuteCommand(fmt.Sprintf("mkdir -p %s", path))
	if err != nil {
		return fmt.Errorf("failed to create directory %s: %w", path, err)
	}

	return nil
}

// DeployWithDockerCompose deploys using docker-compose on remote server
func (d *Deployer) DeployWithDockerCompose(workDir string, outputCallback func(string)) error {
	d.logger.Info("🚀 Deploying with docker-compose", "workdir", workDir)

	// Build command
	buildCmd := fmt.Sprintf("cd %s && docker-compose build", workDir)
	if err := d.ExecuteCommandWithStreaming(buildCmd, outputCallback); err != nil {
		return fmt.Errorf("docker-compose build failed: %w", err)
	}

	// Up command
	upCmd := fmt.Sprintf("cd %s && docker-compose up -d", workDir)
	if err := d.ExecuteCommandWithStreaming(upCmd, outputCallback); err != nil {
		return fmt.Errorf("docker-compose up failed: %w", err)
	}

	d.logger.Info("✅ Deployment completed successfully")
	return nil
}

