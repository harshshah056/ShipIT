package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestValidateService tests service validation without network access
func TestValidateService(t *testing.T) {
	// Enable test mode - skip repository validation
	SkipRepoValidation = true
	defer func() { SkipRepoValidation = false }()

	tests := []struct {
		name    string
		svcName string
		svc     *ServiceConfig
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid service",
			svcName: "frontend",
			svc: &ServiceConfig{
				Repo: "git@bitbucket.org:org/repo.git",
				Port: 3000,
			},
			wantErr: false,
		},
		{
			name:    "missing repo",
			svcName: "frontend",
			svc: &ServiceConfig{
				Port: 3000,
			},
			wantErr: true,
			errMsg:  "frontend.repo is required",
		},
		{
			name:    "port zero",
			svcName: "backend",
			svc: &ServiceConfig{
				Repo: "https://github.com/test/repo.git",
				Port: 0,
			},
			wantErr: true,
			errMsg:  "backend.port must be between 1 and 65535",
		},
		{
			name:    "port negative",
			svcName: "backend",
			svc: &ServiceConfig{
				Repo: "https://github.com/test/repo.git",
				Port: -1,
			},
			wantErr: true,
			errMsg:  "backend.port must be between 1 and 65535",
		},
		{
			name:    "port too high",
			svcName: "frontend",
			svc: &ServiceConfig{
				Repo: "https://github.com/test/repo.git",
				Port: 70000,
			},
			wantErr: true,
			errMsg:  "frontend.port must be between 1 and 65535",
		},
		{
			name:    "port at lower boundary",
			svcName: "frontend",
			svc: &ServiceConfig{
				Repo: "git@bitbucket.org:org/repo.git",
				Port: 1,
			},
			wantErr: false,
		},
		{
			name:    "port at upper boundary",
			svcName: "backend",
			svc: &ServiceConfig{
				Repo: "git@bitbucket.org:org/repo.git",
				Port: 65535,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateService(tt.svcName, tt.svc)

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

// TestValidateDatabase tests database validation
func TestValidateDatabase(t *testing.T) {
	tests := []struct {
		name    string
		db      *DatabaseConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid database config",
			db: &DatabaseConfig{
				Enabled:    true,
				DBName:     "test_db",
				DBUser:     "test_user",
				DBPassword: "test123",
			},
			wantErr: false,
		},
		{
			name: "missing db_name",
			db: &DatabaseConfig{
				Enabled:    true,
				DBUser:     "test_user",
				DBPassword: "test123",
			},
			wantErr: true,
			errMsg:  "database.db_name is required",
		},
		{
			name: "missing db_user",
			db: &DatabaseConfig{
				Enabled:    true,
				DBName:     "test_db",
				DBPassword: "test123",
			},
			wantErr: true,
			errMsg:  "database.db_user is required",
		},
		{
			name: "missing db_password",
			db: &DatabaseConfig{
				Enabled: true,
				DBName:  "test_db",
				DBUser:  "test_user",
			},
			wantErr: true,
			errMsg:  "database.db_password is required",
		},
		{
			name: "all fields empty",
			db: &DatabaseConfig{
				Enabled: true,
			},
			wantErr: true,
			errMsg:  "database.db_name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDatabase(tt.db)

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

