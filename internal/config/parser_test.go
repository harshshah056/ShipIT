package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseConfig(t *testing.T) {
	tests := []struct {
		name        string
		yamlContent string
		wantErr     bool
		validate    func(t *testing.T, cfg *DeploymentConfig)
	}{
		{
			name: "valid fullstack config",
			yamlContent: `
project_name: test-app
domain: test.dev.xyz
frontend:
  repo: https://github.com/test/frontend.git
  port: 3000
backend:
  repo: https://github.com/test/backend.git
  port: 8080
database:
  enabled: true
  db_name: test_db
  db_user: test_user
  db_password: test123
`,
			wantErr: false,
			validate: func(t *testing.T, cfg *DeploymentConfig) {
				assert.Equal(t, "test-app", cfg.ProjectName)
				assert.Equal(t, "test.dev.xyz", cfg.Domain)
				assert.NotNil(t, cfg.Frontend)
				assert.Equal(t, 3000, cfg.Frontend.Port)
				assert.NotNil(t, cfg.Backend)
				assert.Equal(t, 8080, cfg.Backend.Port)
				assert.NotNil(t, cfg.Database)
				assert.True(t, cfg.Database.Enabled)
				assert.Equal(t, "test_db", cfg.Database.DBName)
			},
		},
		{
			name: "frontend only config",
			yamlContent: `
project_name: frontend-app
domain: frontend.dev.xyz
frontend:
  repo: https://github.com/test/react-app.git
  port: 3000
`,
			wantErr: false,
			validate: func(t *testing.T, cfg *DeploymentConfig) {
				assert.Equal(t, "frontend-app", cfg.ProjectName)
				assert.NotNil(t, cfg.Frontend)
				assert.Nil(t, cfg.Backend)
				assert.Nil(t, cfg.Database)
			},
		},
		{
			name: "backend only config",
			yamlContent: `
project_name: api-service
domain: api.dev.xyz
backend:
  repo: https://github.com/test/api.git
  port: 8080
database:
  enabled: true
  db_name: api_db
  db_user: api_user
  db_password: secure123
`,
			wantErr: false,
			validate: func(t *testing.T, cfg *DeploymentConfig) {
				assert.Equal(t, "api-service", cfg.ProjectName)
				assert.Nil(t, cfg.Frontend)
				assert.NotNil(t, cfg.Backend)
				assert.NotNil(t, cfg.Database)
			},
		},
		{
			name: "config with build args",
			yamlContent: `
project_name: build-test
domain: build.dev.xyz
frontend:
  repo: https://github.com/test/app.git
  port: 3000
  build_args:
    NODE_ENV: production
    API_URL: https://api.example.com
  build_command: npm run build
`,
			wantErr: false,
			validate: func(t *testing.T, cfg *DeploymentConfig) {
				assert.NotNil(t, cfg.Frontend.BuildArgs)
				assert.Equal(t, "production", cfg.Frontend.BuildArgs["NODE_ENV"])
				assert.Equal(t, "npm run build", cfg.Frontend.BuildCommand)
			},
		},
		{
			name:        "invalid yaml",
			yamlContent: `invalid: yaml: content: [`,
			wantErr:     true,
		},
		{
			name:        "empty file",
			yamlContent: ``,
			wantErr:     false,
			validate: func(t *testing.T, cfg *DeploymentConfig) {
				assert.Equal(t, "", cfg.ProjectName)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file
			tmpDir := t.TempDir()
			configPath := filepath.Join(tmpDir, "config.yaml")
			err := os.WriteFile(configPath, []byte(tt.yamlContent), 0644)
			require.NoError(t, err)

			// Parse config
			cfg, err := ParseConfig(configPath)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, cfg)

			if tt.validate != nil {
				tt.validate(t, cfg)
			}
		})
	}
}

func TestParseConfigFileNotFound(t *testing.T) {
	_, err := ParseConfig("/nonexistent/config.yaml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read config file")
}

func TestLoadSystemConfig(t *testing.T) {
	// Test default config when file doesn't exist
	cfg, err := LoadSystemConfig()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify defaults
	assert.Equal(t, "localhost", cfg.MySQL.Host)
	assert.Equal(t, 3306, cfg.MySQL.Port)
	assert.Equal(t, "root", cfg.MySQL.RootUser)
	assert.Equal(t, "/opt/shipit", cfg.Workspace.BasePath)
	assert.Equal(t, "/opt/shipit/logs", cfg.Workspace.LogsPath)
	assert.Equal(t, "/etc/nginx/sites-available", cfg.Nginx.SitesAvailable)
	assert.Equal(t, "/etc/nginx/sites-enabled", cfg.Nginx.SitesEnabled)
	assert.Equal(t, "host", cfg.Docker.NetworkMode)
}

