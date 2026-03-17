package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateConfig(t *testing.T) {
	// Enable test mode - skip repository validation
	SkipRepoValidation = true
	defer func() { SkipRepoValidation = false }()

	tests := []struct {
		name    string
		config  *DeploymentConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid fullstack config",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Frontend: &ServiceConfig{
					Repo: "git@bitbucket.org:org/frontend.git",
					Port: 3000,
				},
				Backend: &ServiceConfig{
					Repo: "git@bitbucket.org:org/backend.git",
					Port: 8080,
				},
				Database: &DatabaseConfig{
					Enabled:    true,
					DBName:     "test_db",
					DBUser:     "test_user",
					DBPassword: "test123",
				},
			},
			wantErr: false,
		},
		{
			name: "missing project name",
			config: &DeploymentConfig{
				Domain: "test.dev.xyz",
				Frontend: &ServiceConfig{
					Repo: "https://github.com/test/app.git",
					Port: 3000,
				},
			},
			wantErr: true,
			errMsg:  "project_name is required",
		},
		{
			name: "missing domain",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Frontend: &ServiceConfig{
					Repo: "https://github.com/test/app.git",
					Port: 3000,
				},
			},
			wantErr: true,
			errMsg:  "domain is required",
		},
		{
			name: "missing both frontend and backend",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
			},
			wantErr: true,
			errMsg:  "at least one of frontend or backend must be specified",
		},
		{
			name: "frontend only - valid",
			config: &DeploymentConfig{
				ProjectName: "frontend-app",
				Domain:      "frontend.dev.xyz",
				Frontend: &ServiceConfig{
					Repo: "git@bitbucket.org:org/react-app.git",
					Port: 3000,
				},
			},
			wantErr: false,
		},
		{
			name: "backend only - valid",
			config: &DeploymentConfig{
				ProjectName: "backend-app",
				Domain:      "backend.dev.xyz",
				Backend: &ServiceConfig{
					Repo: "git@bitbucket.org:org/spring-api.git",
					Port: 8080,
				},
			},
			wantErr: false,
		},
		{
			name: "port conflict",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Frontend: &ServiceConfig{
					Repo: "https://github.com/test/frontend.git",
					Port: 8080,
				},
				Backend: &ServiceConfig{
					Repo: "https://github.com/test/backend.git",
					Port: 8080,
				},
			},
			wantErr: true,
			errMsg:  "frontend and backend ports must be different",
		},
		{
			name: "invalid port - zero",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Frontend: &ServiceConfig{
					Repo: "https://github.com/test/app.git",
					Port: 0,
				},
			},
			wantErr: true,
			errMsg:  "port must be between 1 and 65535",
		},
		{
			name: "invalid port - too high",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Frontend: &ServiceConfig{
					Repo: "https://github.com/test/app.git",
					Port: 70000,
				},
			},
			wantErr: true,
			errMsg:  "port must be between 1 and 65535",
		},
		{
			name: "missing repo",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Frontend: &ServiceConfig{
					Port: 3000,
				},
			},
			wantErr: true,
			errMsg:  "frontend.repo is required",
		},
		{
			name: "database enabled but missing db_name",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Backend: &ServiceConfig{
					Repo: "https://github.com/test/backend.git",
					Port: 8080,
				},
				Database: &DatabaseConfig{
					Enabled:    true,
					DBUser:     "user",
					DBPassword: "pass",
				},
			},
			wantErr: true,
			errMsg:  "database.db_name is required",
		},
		{
			name: "database enabled but missing db_user",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Backend: &ServiceConfig{
					Repo: "https://github.com/test/backend.git",
					Port: 8080,
				},
				Database: &DatabaseConfig{
					Enabled:    true,
					DBName:     "testdb",
					DBPassword: "pass",
				},
			},
			wantErr: true,
			errMsg:  "database.db_user is required",
		},
		{
			name: "database enabled but missing db_password",
			config: &DeploymentConfig{
				ProjectName: "test-app",
				Domain:      "test.dev.xyz",
				Backend: &ServiceConfig{
					Repo: "https://github.com/test/backend.git",
					Port: 8080,
				},
				Database: &DatabaseConfig{
					Enabled: true,
					DBName:  "testdb",
					DBUser:  "user",
				},
			},
			wantErr: true,
			errMsg:  "database.db_password is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConfig(tt.config)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

