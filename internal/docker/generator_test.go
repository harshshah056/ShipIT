package docker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harsh/shipit/internal/stack"
	"github.com/harsh/shipit/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGenerator(t *testing.T) {
	logger := utils.GetLogger()
	generator := NewGenerator(logger)

	assert.NotNil(t, generator)
	assert.NotNil(t, generator.logger)
}

func TestGenerate(t *testing.T) {
	logger := utils.GetLogger()
	generator := NewGenerator(logger)

	// Create a temporary directory for tests
	tmpDir, err := os.MkdirTemp("", "shipit-docker-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	tests := []struct {
		name          string
		stackType     stack.Stack
		opts          *GenerateOptions
		shouldGenerate bool
		wantErr       bool
		checkContent  func(t *testing.T, content string)
	}{
		{
			name:          "generate Node.js Dockerfile",
			stackType:     stack.StackNode,
			opts:          &GenerateOptions{Port: 3000},
			shouldGenerate: true,
			wantErr:       false,
			checkContent: func(t *testing.T, content string) {
				assert.Contains(t, content, "FROM node:20")
				assert.Contains(t, content, "npm install")
				assert.Contains(t, content, "npm run build")
				assert.Contains(t, content, "EXPOSE 3000")
				assert.Contains(t, content, `CMD ["npm","start"]`)
			},
		},
		{
			name:          "generate Node.js Dockerfile with custom port",
			stackType:     stack.StackNode,
			opts:          &GenerateOptions{Port: 8080},
			shouldGenerate: true,
			wantErr:       false,
			checkContent: func(t *testing.T, content string) {
				assert.Contains(t, content, "EXPOSE 8080")
			},
		},
		{
			name:          "generate Java Maven Dockerfile",
			stackType:     stack.StackJavaMaven,
			opts:          nil,
			shouldGenerate: true,
			wantErr:       false,
			checkContent: func(t *testing.T, content string) {
				assert.Contains(t, content, "FROM maven:3.9-eclipse-temurin-21 AS build")
				assert.Contains(t, content, "mvn clean package -DskipTests")
				assert.Contains(t, content, "FROM eclipse-temurin:21")
				assert.Contains(t, content, "COPY --from=build /app/target/*.jar app.jar")
				assert.Contains(t, content, `ENTRYPOINT ["java","-jar","app.jar"]`)
			},
		},
		{
			name:          "generate Java Gradle Dockerfile",
			stackType:     stack.StackJavaGradle,
			opts:          nil,
			shouldGenerate: true,
			wantErr:       false,
			checkContent: func(t *testing.T, content string) {
				assert.Contains(t, content, "FROM gradle:8.5-jdk21 AS build")
				assert.Contains(t, content, "gradle build -x test --no-daemon")
				assert.Contains(t, content, "FROM eclipse-temurin:21")
				assert.Contains(t, content, "COPY --from=build /app/build/libs/*.jar app.jar")
				assert.Contains(t, content, `ENTRYPOINT ["java","-jar","app.jar"]`)
			},
		},
		{
			name:          "generate Python Dockerfile",
			stackType:     stack.StackPython,
			opts:          &GenerateOptions{Port: 8000},
			shouldGenerate: true,
			wantErr:       false,
			checkContent: func(t *testing.T, content string) {
				assert.Contains(t, content, "FROM python:3.11-slim")
				assert.Contains(t, content, "pip install --no-cache-dir -r requirements.txt")
				assert.Contains(t, content, "EXPOSE 8000")
				assert.Contains(t, content, `CMD ["python", "app.py"]`)
			},
		},
		{
			name:          "generate Go Dockerfile",
			stackType:     stack.StackGo,
			opts:          nil,
			shouldGenerate: true,
			wantErr:       false,
			checkContent: func(t *testing.T, content string) {
				assert.Contains(t, content, "FROM golang:1.22-alpine AS build")
				assert.Contains(t, content, "go mod download")
				assert.Contains(t, content, "go build -o main .")
				assert.Contains(t, content, "FROM alpine:latest")
				assert.Contains(t, content, "COPY --from=build /app/main .")
				assert.Contains(t, content, `CMD ["./main"]`)
			},
		},
		{
			name:          "skip generation for custom stack",
			stackType:     stack.StackCustom,
			opts:          nil,
			shouldGenerate: false,
			wantErr:       false,
		},
		{
			name:          "error for unknown stack",
			stackType:     stack.StackUnknown,
			opts:          nil,
			shouldGenerate: false,
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a subdirectory for this test
			testDir := filepath.Join(tmpDir, tt.name)
			err := os.MkdirAll(testDir, 0755)
			require.NoError(t, err)

			// Run generation
			err = generator.Generate(testDir, tt.stackType, tt.opts)

			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)

			// Check if Dockerfile was generated
			dockerfilePath := filepath.Join(testDir, "Dockerfile")
			if tt.shouldGenerate {
				assert.True(t, utils.FileExists(dockerfilePath), "Dockerfile should exist")

				// Read and verify content
				content, err := utils.ReadFile(dockerfilePath)
				require.NoError(t, err)

				if tt.checkContent != nil {
					tt.checkContent(t, content)
				}
			} else {
				assert.False(t, utils.FileExists(dockerfilePath), "Dockerfile should not exist")
			}
		})
	}
}

func TestGenerateNonexistentDirectory(t *testing.T) {
	logger := utils.GetLogger()
	generator := NewGenerator(logger)

	err := generator.Generate("/nonexistent/path", stack.StackNode, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "directory does not exist")
}

func TestGenerateWithNilOptions(t *testing.T) {
	logger := utils.GetLogger()
	generator := NewGenerator(logger)

	tmpDir, err := os.MkdirTemp("", "shipit-docker-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Test Node.js with nil options (should use default port)
	err = generator.Generate(tmpDir, stack.StackNode, nil)
	require.NoError(t, err)

	content, err := utils.ReadFile(filepath.Join(tmpDir, "Dockerfile"))
	require.NoError(t, err)
	assert.Contains(t, content, "EXPOSE 3000") // Default port
}

func TestDockerfileTemplates(t *testing.T) {
	logger := utils.GetLogger()
	generator := NewGenerator(logger)

	tests := []struct {
		name      string
		stackType stack.Stack
		mustContain []string
	}{
		{
			name:      "Node.js template structure",
			stackType: stack.StackNode,
			mustContain: []string{
				"FROM node:20",
				"WORKDIR /app",
				"COPY . .",
				"RUN npm install",
				"RUN npm run build",
				"EXPOSE",
				"CMD",
			},
		},
		{
			name:      "Java Maven multi-stage build",
			stackType: stack.StackJavaMaven,
			mustContain: []string{
				"FROM maven:3.9-eclipse-temurin-21 AS build",
				"FROM eclipse-temurin:21",
				"COPY --from=build",
				"mvn clean package -DskipTests",
			},
		},
		{
			name:      "Java Gradle multi-stage build",
			stackType: stack.StackJavaGradle,
			mustContain: []string{
				"FROM gradle:8.5-jdk21 AS build",
				"FROM eclipse-temurin:21",
				"COPY --from=build",
				"gradle build -x test --no-daemon",
			},
		},
		{
			name:      "Python template structure",
			stackType: stack.StackPython,
			mustContain: []string{
				"FROM python:3.11-slim",
				"WORKDIR /app",
				"pip install --no-cache-dir -r requirements.txt",
				"EXPOSE",
			},
		},
		{
			name:      "Go multi-stage build",
			stackType: stack.StackGo,
			mustContain: []string{
				"FROM golang:1.22-alpine AS build",
				"FROM alpine:latest",
				"COPY --from=build",
				"go mod download",
				"go build -o main .",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir, err := os.MkdirTemp("", "shipit-docker-test-*")
			require.NoError(t, err)
			defer os.RemoveAll(tmpDir)

			err = generator.Generate(tmpDir, tt.stackType, &GenerateOptions{Port: 8080})
			require.NoError(t, err)

			content, err := utils.ReadFile(filepath.Join(tmpDir, "Dockerfile"))
			require.NoError(t, err)

			for _, mustContain := range tt.mustContain {
				assert.Contains(t, content, mustContain, "Template should contain: %s", mustContain)
			}
		})
	}
}

func TestDockerfileNotEmpty(t *testing.T) {
	logger := utils.GetLogger()
	generator := NewGenerator(logger)

	tmpDir, err := os.MkdirTemp("", "shipit-docker-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	stacks := []stack.Stack{
		stack.StackNode,
		stack.StackJavaMaven,
		stack.StackJavaGradle,
		stack.StackPython,
		stack.StackGo,
	}

	for _, s := range stacks {
		t.Run(s.String(), func(t *testing.T) {
			testDir := filepath.Join(tmpDir, s.String())
			err := os.MkdirAll(testDir, 0755)
			require.NoError(t, err)

			err = generator.Generate(testDir, s, nil)
			require.NoError(t, err)

			content, err := utils.ReadFile(filepath.Join(testDir, "Dockerfile"))
			require.NoError(t, err)
			assert.NotEmpty(t, content)
			assert.True(t, len(content) > 50, "Dockerfile should have substantial content")
			assert.True(t, strings.HasPrefix(content, "FROM "), "Dockerfile should start with FROM")
		})
	}
}

