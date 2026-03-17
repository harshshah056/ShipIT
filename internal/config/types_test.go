package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeProjectName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple name",
			input:    "myapp",
			expected: "myapp",
		},
		{
			name:     "name with spaces",
			input:    "my app",
			expected: "my_app",
		},
		{
			name:     "name with hyphens",
			input:    "my-app",
			expected: "my_app",
		},
		{
			name:     "name with mixed case",
			input:    "MyApp",
			expected: "myapp",
		},
		{
			name:     "complex name",
			input:    "My-Cool App",
			expected: "my_cool_app",
		},
		{
			name:     "name with multiple spaces",
			input:    "my  app  name",
			expected: "my__app__name",
		},
		{
			name:     "name with multiple hyphens",
			input:    "my--app--name",
			expected: "my__app__name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeProjectName(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDeploymentConfigStructure(t *testing.T) {
	// Test that we can create a complete config
	cfg := &DeploymentConfig{
		ProjectName: "test-app",
		Domain:      "test.dev.xyz",
		Frontend: &ServiceConfig{
			Repo: "https://github.com/test/frontend.git",
			Port: 3000,
			BuildArgs: map[string]string{
				"NODE_ENV": "production",
				"API_URL":  "https://api.example.com",
			},
			BuildCommand: "npm run build",
			EnvFile:      ".env.frontend",
		},
		Backend: &ServiceConfig{
			Repo:         "https://github.com/test/backend.git",
			Port:         8080,
			BuildArgs:    map[string]string{"SPRING_PROFILE": "prod"},
			BuildCommand: "mvn clean package",
			EnvFile:      ".env.backend",
		},
		Database: &DatabaseConfig{
			Enabled:    true,
			DBName:     "test_db",
			DBUser:     "test_user",
			DBPassword: "test123",
		},
	}

	assert.NotNil(t, cfg)
	assert.Equal(t, "test-app", cfg.ProjectName)
	assert.NotNil(t, cfg.Frontend)
	assert.NotNil(t, cfg.Backend)
	assert.NotNil(t, cfg.Database)
	assert.Equal(t, 2, len(cfg.Frontend.BuildArgs))
	assert.Equal(t, "production", cfg.Frontend.BuildArgs["NODE_ENV"])
	assert.Equal(t, "https://api.example.com", cfg.Frontend.BuildArgs["API_URL"])
	assert.Equal(t, 1, len(cfg.Backend.BuildArgs))
	assert.Equal(t, "prod", cfg.Backend.BuildArgs["SPRING_PROFILE"])
}

func TestSystemConfigStructure(t *testing.T) {
	cfg := &SystemConfig{
		MySQL: MySQLConfig{
			Host:         "localhost",
			Port:         3306,
			RootUser:     "root",
			RootPassword: "password",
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

	assert.NotNil(t, cfg)
	assert.Equal(t, "localhost", cfg.MySQL.Host)
	assert.Equal(t, 3306, cfg.MySQL.Port)
	assert.Equal(t, "/opt/shipit", cfg.Workspace.BasePath)
	assert.Equal(t, "host", cfg.Docker.NetworkMode)
}

