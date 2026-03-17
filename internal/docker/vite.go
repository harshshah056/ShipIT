package docker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/harsh/shipit/internal/utils"
)

// ViteConfigUpdater handles Vite configuration updates
type ViteConfigUpdater struct {
	logger interface {
		Infow(msg string, keysAndValues ...interface{})
		Warnw(msg string, keysAndValues ...interface{})
	}
}

// NewViteConfigUpdater creates a new Vite config updater
func NewViteConfigUpdater(logger interface {
	Infow(msg string, keysAndValues ...interface{})
	Warnw(msg string, keysAndValues ...interface{})
}) *ViteConfigUpdater {
	return &ViteConfigUpdater{logger: logger}
}

// IsViteProject checks if the project uses Vite
func (v *ViteConfigUpdater) IsViteProject(projectPath string) bool {
	// Check for vite.config.ts or vite.config.js
	viteConfigTS := filepath.Join(projectPath, "vite.config.ts")
	viteConfigJS := filepath.Join(projectPath, "vite.config.js")
	
	if utils.FileExists(viteConfigTS) || utils.FileExists(viteConfigJS) {
		return true
	}

	// Check package.json for vite dependency
	packageJSON := filepath.Join(projectPath, "package.json")
	if !utils.FileExists(packageJSON) {
		return false
	}

	data, err := os.ReadFile(packageJSON)
	if err != nil {
		return false
	}

	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}

	_, hasVite := pkg.Dependencies["vite"]
	_, hasViteDev := pkg.DevDependencies["vite"]
	return hasVite || hasViteDev
}

// AddAllowedHost adds a domain to the Vite config's allowedHosts
func (v *ViteConfigUpdater) AddAllowedHost(projectPath, domain string) error {
	// Find vite config file
	viteConfigPath := ""
	viteConfigTS := filepath.Join(projectPath, "vite.config.ts")
	viteConfigJS := filepath.Join(projectPath, "vite.config.js")

	if utils.FileExists(viteConfigTS) {
		viteConfigPath = viteConfigTS
	} else if utils.FileExists(viteConfigJS) {
		viteConfigPath = viteConfigJS
	} else {
		return fmt.Errorf("vite config file not found")
	}

	v.logger.Infow("Updating Vite config", "path", viteConfigPath, "domain", domain)

	// Read the config file
	content, err := os.ReadFile(viteConfigPath)
	if err != nil {
		return fmt.Errorf("failed to read vite config: %w", err)
	}

	configStr := string(content)

	// Check if allowedHosts already exists
	if strings.Contains(configStr, "allowedHosts") {
		// Update existing allowedHosts
		configStr = v.updateExistingAllowedHosts(configStr, domain)
	} else {
		// Add allowedHosts to server config
		configStr = v.addAllowedHostsToConfig(configStr, domain)
	}

	// Write back the updated config
	if err := os.WriteFile(viteConfigPath, []byte(configStr), 0644); err != nil {
		return fmt.Errorf("failed to write vite config: %w", err)
	}

	v.logger.Infow("Vite config updated successfully", "domain", domain)
	return nil
}

// updateExistingAllowedHosts updates an existing allowedHosts array
func (v *ViteConfigUpdater) updateExistingAllowedHosts(config, domain string) string {
	// Check if domain is already in the list
	if strings.Contains(config, fmt.Sprintf("'%s'", domain)) || strings.Contains(config, fmt.Sprintf("\"%s\"", domain)) {
		v.logger.Infow("Domain already in allowedHosts", "domain", domain)
		return config
	}

	// Find the allowedHosts array and add the domain
	re := regexp.MustCompile(`allowedHosts:\s*\[(.*?)\]`)
	matches := re.FindStringSubmatch(config)
	if len(matches) > 1 {
		existingHosts := matches[1]
		newHosts := fmt.Sprintf("%s, '%s'", existingHosts, domain)
		return re.ReplaceAllString(config, fmt.Sprintf("allowedHosts: [%s]", newHosts))
	}

	return config
}

// addAllowedHostsToConfig adds allowedHosts to the server configuration
func (v *ViteConfigUpdater) addAllowedHostsToConfig(config, domain string) string {
	// Look for server: { ... } block
	serverBlockRe := regexp.MustCompile(`server:\s*\{`)
	if !serverBlockRe.MatchString(config) {
		v.logger.Warnw("No server block found in vite config, cannot add allowedHosts")
		return config
	}

	// Add allowedHosts after the opening brace of server block
	allowedHostsLine := fmt.Sprintf("\n        allowedHosts: ['%s', 'localhost', '127.0.0.1'],", domain)
	
	// Replace server: { with server: { \n allowedHosts: [...]
	re := regexp.MustCompile(`(server:\s*\{\s*)`)
	return re.ReplaceAllString(config, fmt.Sprintf("${1}%s", allowedHostsLine))
}

