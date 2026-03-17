package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/harsh/shipit/internal/utils"
)

// ValidateConfig validates the deployment configuration
func ValidateConfig(cfg *DeploymentConfig) error {
	// Validate project name
	if cfg.ProjectName == "" {
		return fmt.Errorf("project_name is required")
	}

	// Validate domain
	if cfg.Domain == "" {
		return fmt.Errorf("domain is required")
	}

	// At least one of frontend or backend must exist
	if cfg.Frontend == nil && cfg.Backend == nil {
		return fmt.Errorf("at least one of frontend or backend must be specified")
	}

	// Validate frontend if present
	if cfg.Frontend != nil {
		if err := validateService("frontend", cfg.Frontend); err != nil {
			return err
		}
	}

	// Validate backend if present
	if cfg.Backend != nil {
		if err := validateService("backend", cfg.Backend); err != nil {
			return err
		}
	}

	// Validate port conflicts
	if cfg.Frontend != nil && cfg.Backend != nil {
		if cfg.Frontend.Port == cfg.Backend.Port {
			return fmt.Errorf("frontend and backend ports must be different")
		}
	}

	// Validate database config if enabled
	if cfg.Database != nil && cfg.Database.Enabled {
		if err := validateDatabase(cfg.Database); err != nil {
			return err
		}
	}

	// Check if domain config already exists
	if err := validateDomainNotExists(cfg.Domain); err != nil {
		return err
	}

	return nil
}

// SkipRepoValidation is a flag to skip repository validation (useful for testing)
var SkipRepoValidation = false

// validateService validates a service configuration
func validateService(name string, svc *ServiceConfig) error {
	if svc.Repo == "" {
		return fmt.Errorf("%s.repo is required", name)
	}

	if svc.Port <= 0 || svc.Port > 65535 {
		return fmt.Errorf("%s.port must be between 1 and 65535", name)
	}

	// Validate repository accessibility (skip in test mode)
	if !SkipRepoValidation {
		if err := validateRepository(svc.Repo); err != nil {
			return fmt.Errorf("%s repository validation failed: %w", name, err)
		}
	}

	return nil
}

// validateDatabase validates database configuration
func validateDatabase(db *DatabaseConfig) error {
	if db.DBName == "" {
		return fmt.Errorf("database.db_name is required when database is enabled")
	}

	if db.DBUser == "" {
		return fmt.Errorf("database.db_user is required when database is enabled")
	}

	if db.DBPassword == "" {
		return fmt.Errorf("database.db_password is required when database is enabled")
	}

	return nil
}

// validateRepository validates repository accessibility
func validateRepository(repo string) error {
	logger := utils.GetLogger()
	logger.Infow("Validating repository", "repo", repo)

	result := utils.ExecCommand("git", "ls-remote", repo)
	if result.Error != nil {
		return fmt.Errorf("repository not accessible: %s (error: %v)", repo, result.Error)
	}

	logger.Infow("Repository validated successfully", "repo", repo)
	return nil
}

// validateDomainNotExists checks if domain config already exists
func validateDomainNotExists(domain string) error {
	sysConfig, err := LoadSystemConfig()
	if err != nil {
		return err
	}

	configPath := filepath.Join(sysConfig.Nginx.SitesAvailable, domain+".conf")
	if _, err := os.Stat(configPath); err == nil {
		return fmt.Errorf("domain %s already exists (config: %s)", domain, configPath)
	}

	return nil
}

// SanitizeProjectName sanitizes project name for use in file/container names
func SanitizeProjectName(name string) string {
	// Replace spaces and special characters with underscores
	name = strings.ReplaceAll(name, " ", "_")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ToLower(name)
	return name
}

