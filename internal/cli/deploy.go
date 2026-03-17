package cli

import (
	"fmt"

	"github.com/harsh/shipit/internal/config"
	"github.com/harsh/shipit/internal/deploy"
	"github.com/harsh/shipit/internal/utils"
	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy [deployment.yaml]",
	Short: "Deploy an application using the provided configuration",
	Long: `Deploy an application by providing a deployment.yaml configuration file.
	
Example:
  shipit deploy deployment.yaml`,
	Args: cobra.ExactArgs(1),
	RunE: runDeploy,
}

func init() {
	rootCmd.AddCommand(deployCmd)
}

func runDeploy(cmd *cobra.Command, args []string) error {
	configPath := args[0]
	logger := utils.GetLogger()

	logger.Info("Starting deployment", "config", configPath)

	// Parse configuration
	cfg, err := config.ParseConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to parse configuration: %w", err)
	}

	// Validate configuration
	if err := config.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	// Create deployment engine
	engine := deploy.NewEngine(cfg)

	// Execute deployment
	if err := engine.Deploy(); err != nil {
		logger.Error("Deployment failed", "error", err)
		return fmt.Errorf("deployment failed: %w", err)
	}

	logger.Info("Deployment successful")
	fmt.Printf("\n✅ Deployment successful\n\n")
	fmt.Printf("Application URL:\n")
	fmt.Printf("  http://%s\n\n", cfg.Domain)

	return nil
}

