package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ParseConfig parses the deployment configuration file
func ParseConfig(path string) (*DeploymentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config DeploymentConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return &config, nil
}

// LoadSystemConfig loads the system configuration
func LoadSystemConfig() (*SystemConfig, error) {
	configPath := "/etc/shipit/config.yaml"
	
	// If system config doesn't exist, use defaults
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return getDefaultSystemConfig(), nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read system config: %w", err)
	}

	var config SystemConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse system config: %w", err)
	}

	// Expand environment variables
	if config.MySQL.RootPassword == "" {
		config.MySQL.RootPassword = os.Getenv("MYSQL_ROOT_PASSWORD")
	}

	return &config, nil
}

// getDefaultSystemConfig returns default system configuration
func getDefaultSystemConfig() *SystemConfig {
	return &SystemConfig{
		MySQL: MySQLConfig{
			Host:         "localhost",
			Port:         3306,
			RootUser:     "root",
			RootPassword: os.Getenv("MYSQL_ROOT_PASSWORD"),
		},
		Workspace: WorkspaceConfig{
			BasePath: "/opt/shipit",
			LogsPath: "/opt/shipit/logs",
		},
		Nginx: NginxConfig{
			SitesAvailable: "/etc/nginx/sites-available",
			SitesEnabled:   "/etc/nginx/sites-enabled",
			ReloadCommand:  "systemctl reload nginx",
			TestCommand:    "nginx -t",
		},
		Docker: DockerConfig{
			NetworkMode: "host",
		},
	}
}

