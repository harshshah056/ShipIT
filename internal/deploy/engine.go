package deploy

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/harsh/shipit/internal/config"
	"github.com/harsh/shipit/internal/remote"
	"github.com/harsh/shipit/internal/utils"
)

// Engine represents the deployment engine
type Engine struct {
	config    *config.DeploymentConfig
	sysConfig *config.SystemConfig
	logger    *zap.SugaredLogger
}

// NewEngine creates a new deployment engine
func NewEngine(cfg *config.DeploymentConfig) *Engine {
	sysConfig, err := config.LoadSystemConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load system config: %v", err))
	}

	return &Engine{
		config:    cfg,
		sysConfig: sysConfig,
		logger:    utils.GetLogger(),
	}
}

// Deploy executes the deployment
func (e *Engine) Deploy() error {
	e.logger.Info("🚀 Starting deployment", "project", e.config.ProjectName)

	// Check if remote deployment is enabled
	if e.config.Remote != nil && e.config.Remote.Enabled {
		return e.deployRemote()
	}

	// Local deployment (existing behavior)
	return e.deployLocal()
}

// deployLocal executes local deployment
func (e *Engine) deployLocal() error {
	e.logger.Info("📍 Deploying to local machine")

	// TODO: Implement local deployment steps
	// This will be implemented in Phase 9

	return nil
}

// deployRemote executes remote deployment
func (e *Engine) deployRemote() error {
	e.logger.Info("🌐 Deploying to remote server", "host", e.config.Remote.Host)

	// Step 1: Connect to remote server
	connMgr := remote.NewConnectionManager(e.config.Remote)
	if err := connMgr.Connect(); err != nil {
		return fmt.Errorf("failed to connect to remote server: %w", err)
	}
	defer connMgr.Close()

	// Step 2: Create deployer and file transfer
	deployer := remote.NewDeployer(connMgr.GetClient())
	transfer, err := remote.NewFileTransfer(connMgr.GetClient())
	if err != nil {
		return fmt.Errorf("failed to create file transfer: %w", err)
	}
	defer transfer.Close()

	// Step 3: Verify Docker is installed on remote
	if err := deployer.CheckDocker(); err != nil {
		return err
	}

	if err := deployer.CheckDockerCompose(); err != nil {
		return err
	}

	// Step 4: Create workspace directory on remote
	workspace := e.config.Remote.Workspace
	if workspace == "" {
		workspace = fmt.Sprintf("/opt/deployments/%s", e.config.ProjectName)
	}

	if err := deployer.CreateDirectory(workspace); err != nil {
		return err
	}

	e.logger.Info("✅ Remote deployment preparation completed", "workspace", workspace)

	// TODO: Implement remaining deployment steps:
	// - Transfer Dockerfiles
	// - Transfer docker-compose.yml
	// - Execute docker-compose build
	// - Execute docker-compose up

	return nil
}

