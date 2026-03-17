package nginx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/harsh/shipit/internal/utils"
	"go.uber.org/zap"
)

// Generator handles NGINX configuration generation
type Generator struct {
	logger *zap.SugaredLogger
}

// Config represents NGINX configuration parameters
type Config struct {
	Domain        string
	FrontendPort  int
	BackendPort   int
	HasFrontend   bool
	HasBackend    bool
	UseHTTPS      bool
	SSLCertPath   string
	SSLKeyPath    string
}

// NewGenerator creates a new NGINX generator
func NewGenerator(logger *zap.SugaredLogger) *Generator {
	return &Generator{
		logger: logger,
	}
}

// Generate generates NGINX configuration file
func (g *Generator) Generate(config *Config) (string, error) {
	g.logger.Info("Generating NGINX configuration", "domain", config.Domain)

	// Validate config
	if config.Domain == "" {
		return "", fmt.Errorf("domain is required")
	}

	if !config.HasFrontend && !config.HasBackend {
		return "", fmt.Errorf("at least one service (frontend or backend) is required")
	}

	// Generate configuration content
	content, err := g.generateConfig(config)
	if err != nil {
		return "", fmt.Errorf("failed to generate config: %w", err)
	}

	g.logger.Info("NGINX configuration generated successfully")
	return content, nil
}

// generateConfig creates the NGINX configuration content
func (g *Generator) generateConfig(config *Config) (string, error) {
	tmpl := `server {
    listen 80;
    server_name {{ .Domain }};

    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;

    # Logging
    access_log /var/log/nginx/{{ .Domain }}_access.log;
    error_log /var/log/nginx/{{ .Domain }}_error.log;

    # Client body size limit
    client_max_body_size 100M;
{{- if .HasBackend }}

    # Backend API routing
    location /api {
        proxy_pass http://localhost:{{ .BackendPort }};
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_read_timeout 300s;
        proxy_connect_timeout 75s;
    }
{{- end }}
{{- if .HasFrontend }}

    # Frontend routing
    location / {
        proxy_pass http://localhost:{{ .FrontendPort }};
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
{{- end }}
}
`

	t, err := template.New("nginx").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := t.Execute(&buf, config); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// SaveConfig saves the NGINX configuration to a file
func (g *Generator) SaveConfig(config *Config, outputPath string) error {
	content, err := g.Generate(config)
	if err != nil {
		return err
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write config file
	if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	g.logger.Info("NGINX config saved", "path", outputPath)
	return nil
}

// GetConfigPath returns the path for the NGINX config file
func (g *Generator) GetConfigPath(domain string, sitesAvailable bool) string {
	filename := fmt.Sprintf("%s.conf", domain)

	if sitesAvailable {
		return filepath.Join("/etc/nginx/sites-available", filename)
	}
	return filepath.Join("/etc/nginx/sites-enabled", filename)
}

// ConfigExists checks if a config file already exists for the domain
func (g *Generator) ConfigExists(domain string) bool {
	availablePath := g.GetConfigPath(domain, true)
	enabledPath := g.GetConfigPath(domain, false)

	return utils.FileExists(availablePath) || utils.FileExists(enabledPath)
}

// CreateSymlink creates a symlink from sites-available to sites-enabled
func (g *Generator) CreateSymlink(domain string) error {
	availablePath := g.GetConfigPath(domain, true)
	enabledPath := g.GetConfigPath(domain, false)

	// Check if source exists
	if !utils.FileExists(availablePath) {
		return fmt.Errorf("config file not found: %s", availablePath)
	}

	// Check if symlink already exists
	if utils.FileExists(enabledPath) {
		g.logger.Info("Symlink already exists", "path", enabledPath)
		return nil
	}

	// Create symlink
	if err := os.Symlink(availablePath, enabledPath); err != nil {
		return fmt.Errorf("failed to create symlink: %w", err)
	}

	g.logger.Info("Symlink created", "from", availablePath, "to", enabledPath)
	return nil
}

// ValidateConfig validates NGINX configuration using nginx -t
func (g *Generator) ValidateConfig() error {
	g.logger.Info("Validating NGINX configuration")

	result := utils.ExecCommand("nginx", "-t")
	if result.Error != nil {
		return fmt.Errorf("nginx validation failed: %w\nStderr: %s", result.Error, result.Stderr)
	}

	g.logger.Info("NGINX configuration is valid")
	return nil
}

// ReloadNginx reloads NGINX to apply new configuration
func (g *Generator) ReloadNginx() error {
	g.logger.Info("Reloading NGINX")

	result := utils.ExecCommand("systemctl", "reload", "nginx")
	if result.Error != nil {
		// Try alternative reload method
		result = utils.ExecCommand("nginx", "-s", "reload")
		if result.Error != nil {
			return fmt.Errorf("nginx reload failed: %w\nStderr: %s", result.Error, result.Stderr)
		}
	}

	g.logger.Info("NGINX reloaded successfully")
	return nil
}

// Deploy performs the complete NGINX deployment process
func (g *Generator) Deploy(config *Config) error {
	g.logger.Info("Deploying NGINX configuration", "domain", config.Domain)

	// Check if config already exists
	if g.ConfigExists(config.Domain) {
		return fmt.Errorf("NGINX config already exists for domain: %s", config.Domain)
	}

	// Generate and save config
	availablePath := g.GetConfigPath(config.Domain, true)
	if err := g.SaveConfig(config, availablePath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Create symlink
	if err := g.CreateSymlink(config.Domain); err != nil {
		return fmt.Errorf("failed to create symlink: %w", err)
	}

	// Validate config
	if err := g.ValidateConfig(); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	// Reload NGINX
	if err := g.ReloadNginx(); err != nil {
		return fmt.Errorf("nginx reload failed: %w", err)
	}

	g.logger.Info("NGINX configuration deployed successfully", "domain", config.Domain)
	return nil
}

// Remove removes NGINX configuration for a domain
func (g *Generator) Remove(domain string) error {
	g.logger.Info("Removing NGINX configuration", "domain", domain)

	availablePath := g.GetConfigPath(domain, true)
	enabledPath := g.GetConfigPath(domain, false)

	// Remove symlink
	if utils.FileExists(enabledPath) {
		if err := os.Remove(enabledPath); err != nil {
			return fmt.Errorf("failed to remove symlink: %w", err)
		}
		g.logger.Info("Symlink removed", "path", enabledPath)
	}

	// Remove config file
	if utils.FileExists(availablePath) {
		if err := os.Remove(availablePath); err != nil {
			return fmt.Errorf("failed to remove config file: %w", err)
		}
		g.logger.Info("Config file removed", "path", availablePath)
	}

	// Reload NGINX
	if err := g.ReloadNginx(); err != nil {
		g.logger.Warn("Failed to reload NGINX after removal", "error", err)
	}

	g.logger.Info("NGINX configuration removed successfully", "domain", domain)
	return nil
}

// GetStatus returns the status of NGINX
func (g *Generator) GetStatus() (string, error) {
	result := utils.ExecCommand("systemctl", "status", "nginx")
	return result.Stdout, result.Error
}

// IsNginxInstalled checks if NGINX is installed
func (g *Generator) IsNginxInstalled() bool {
	result := utils.ExecCommand("nginx", "-v")
	return result.Error == nil
}

