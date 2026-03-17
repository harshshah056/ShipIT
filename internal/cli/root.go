package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "shipit",
	Short: "ShipIt - Self-hosted deployment automation platform",
	Long: `ShipIt is a self-hosted deployment automation platform that allows you to deploy 
backend and/or frontend applications on a server by providing only minimal configuration.

It automates:
  - Repository cloning
  - Stack detection
  - Dockerfile generation
  - Container deployment
  - MySQL database provisioning
  - NGINX reverse proxy configuration
  - Domain routing`,
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags can be added here
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose logging")
	rootCmd.PersistentFlags().BoolP("debug", "d", false, "Enable debug mode")
}

