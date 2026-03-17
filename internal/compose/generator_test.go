package compose

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harsh/shipit/internal/utils"
)

func TestNewGenerator(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)
	
	if gen == nil {
		t.Fatal("NewGenerator returned nil")
	}
	if gen.logger == nil {
		t.Error("Generator logger is nil")
	}
}

func TestGenerate_FrontendOnly(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)
	
	// Create temp workspace
	tmpDir := t.TempDir()
	
	config := &ComposeConfig{
		ProjectName: "test-app",
		Frontend: &ServiceConfig{
			Name: "frontend",
			Port: 3000,
		},
	}
	
	err := gen.Generate(tmpDir, config)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	
	// Verify file exists
	composePath := filepath.Join(tmpDir, "docker-compose.yml")
	if _, err := os.Stat(composePath); os.IsNotExist(err) {
		t.Fatal("docker-compose.yml was not created")
	}
	
	// Read and verify content
	content, err := os.ReadFile(composePath)
	if err != nil {
		t.Fatalf("Failed to read docker-compose.yml: %v", err)
	}
	
	contentStr := string(content)
	
	// Check for required elements
	if !strings.Contains(contentStr, "version:") {
		t.Error("Missing version declaration")
	}
	if !strings.Contains(contentStr, "services:") {
		t.Error("Missing services section")
	}
	if !strings.Contains(contentStr, "frontend:") {
		t.Error("Missing frontend service")
	}
	if !strings.Contains(contentStr, "test-app_frontend") {
		t.Error("Missing correct container name")
	}
	if !strings.Contains(contentStr, "3000:3000") {
		t.Error("Missing correct port mapping")
	}
	if !strings.Contains(contentStr, "network_mode: host") {
		t.Error("Missing host network mode")
	}
}

func TestGenerate_BackendOnly(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)
	
	tmpDir := t.TempDir()
	
	config := &ComposeConfig{
		ProjectName: "api-service",
		Backend: &ServiceConfig{
			Name: "backend",
			Port: 8080,
		},
	}
	
	err := gen.Generate(tmpDir, config)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	
	content, err := os.ReadFile(filepath.Join(tmpDir, "docker-compose.yml"))
	if err != nil {
		t.Fatalf("Failed to read docker-compose.yml: %v", err)
	}
	
	contentStr := string(content)
	
	if !strings.Contains(contentStr, "backend:") {
		t.Error("Missing backend service")
	}
	if !strings.Contains(contentStr, "api-service_backend") {
		t.Error("Missing correct container name")
	}
	if !strings.Contains(contentStr, "8080:8080") {
		t.Error("Missing correct port mapping")
	}
}

func TestGenerate_FullStack(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)
	
	tmpDir := t.TempDir()
	
	config := &ComposeConfig{
		ProjectName: "fullstack-app",
		Frontend: &ServiceConfig{
			Name: "frontend",
			Port: 3000,
		},
		Backend: &ServiceConfig{
			Name: "backend",
			Port: 8080,
		},
		Database: &DatabaseConfig{
			Enabled:    true,
			DBName:     "app_db",
			DBUser:     "app_user",
			DBPassword: "secret123",
		},
	}
	
	err := gen.Generate(tmpDir, config)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	
	content, err := os.ReadFile(filepath.Join(tmpDir, "docker-compose.yml"))
	if err != nil {
		t.Fatalf("Failed to read docker-compose.yml: %v", err)
	}
	
	contentStr := string(content)
	
	// Check both services
	if !strings.Contains(contentStr, "frontend:") {
		t.Error("Missing frontend service")
	}
	if !strings.Contains(contentStr, "backend:") {
		t.Error("Missing backend service")
	}
	
	// Check database environment variables
	if !strings.Contains(contentStr, "DB_NAME=app_db") {
		t.Error("Missing DB_NAME environment variable")
	}
	if !strings.Contains(contentStr, "DB_USER=app_user") {
		t.Error("Missing DB_USER environment variable")
	}
	if !strings.Contains(contentStr, "DB_PASSWORD=secret123") {
		t.Error("Missing DB_PASSWORD environment variable")
	}
}

func TestGenerate_ContainerNaming(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)

	tmpDir := t.TempDir()

	tests := []struct {
		name          string
		projectName   string
		expectedFront string
		expectedBack  string
	}{
		{
			name:          "Simple name",
			projectName:   "myapp",
			expectedFront: "myapp_frontend",
			expectedBack:  "myapp_backend",
		},
		{
			name:          "Name with dash",
			projectName:   "my-app",
			expectedFront: "my-app_frontend",
			expectedBack:  "my-app_backend",
		},
		{
			name:          "Name with underscore",
			projectName:   "my_app",
			expectedFront: "my_app_frontend",
			expectedBack:  "my_app_backend",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &ComposeConfig{
				ProjectName: tt.projectName,
				Frontend: &ServiceConfig{
					Name: "frontend",
					Port: 3000,
				},
				Backend: &ServiceConfig{
					Name: "backend",
					Port: 8080,
				},
			}

			err := gen.Generate(tmpDir, config)
			if err != nil {
				t.Fatalf("Generate failed: %v", err)
			}

			content, _ := os.ReadFile(filepath.Join(tmpDir, "docker-compose.yml"))
			contentStr := string(content)

			if !strings.Contains(contentStr, tt.expectedFront) {
				t.Errorf("Expected frontend container name %s not found", tt.expectedFront)
			}
			if !strings.Contains(contentStr, tt.expectedBack) {
				t.Errorf("Expected backend container name %s not found", tt.expectedBack)
			}
		})
	}
}

func TestGetComposeContent(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)

	tmpDir := t.TempDir()

	config := &ComposeConfig{
		ProjectName: "test-app",
		Frontend: &ServiceConfig{
			Name: "frontend",
			Port: 3000,
		},
	}

	// Generate compose file
	err := gen.Generate(tmpDir, config)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Get content
	content, err := gen.GetComposeContent(tmpDir)
	if err != nil {
		t.Fatalf("GetComposeContent failed: %v", err)
	}

	if len(content) == 0 {
		t.Error("GetComposeContent returned empty string")
	}

	if !strings.Contains(content, "version:") {
		t.Error("Content missing version declaration")
	}
}

func TestValidateCompose(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)

	t.Run("Valid compose file", func(t *testing.T) {
		tmpDir := t.TempDir()

		config := &ComposeConfig{
			ProjectName: "test-app",
			Frontend: &ServiceConfig{
				Name: "frontend",
				Port: 3000,
			},
		}

		gen.Generate(tmpDir, config)

		err := gen.ValidateCompose(tmpDir)
		if err != nil {
			t.Errorf("ValidateCompose failed for valid file: %v", err)
		}
	})

	t.Run("Missing compose file", func(t *testing.T) {
		tmpDir := t.TempDir()

		err := gen.ValidateCompose(tmpDir)
		if err == nil {
			t.Error("ValidateCompose should fail for missing file")
		}
	})

	t.Run("Empty compose file", func(t *testing.T) {
		tmpDir := t.TempDir()

		// Create empty file
		composePath := filepath.Join(tmpDir, "docker-compose.yml")
		os.WriteFile(composePath, []byte(""), 0644)

		err := gen.ValidateCompose(tmpDir)
		if err == nil {
			t.Error("ValidateCompose should fail for empty file")
		}
	})
}

func TestGenerate_CustomPorts(t *testing.T) {
	logger := utils.GetLogger()
	gen := NewGenerator(logger)

	tmpDir := t.TempDir()

	config := &ComposeConfig{
		ProjectName: "custom-ports",
		Frontend: &ServiceConfig{
			Name: "frontend",
			Port: 4200,
		},
		Backend: &ServiceConfig{
			Name: "backend",
			Port: 9090,
		},
	}

	err := gen.Generate(tmpDir, config)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	content, _ := os.ReadFile(filepath.Join(tmpDir, "docker-compose.yml"))
	contentStr := string(content)

	if !strings.Contains(contentStr, "4200:4200") {
		t.Error("Missing custom frontend port 4200")
	}
	if !strings.Contains(contentStr, "9090:9090") {
		t.Error("Missing custom backend port 9090")
	}
}

