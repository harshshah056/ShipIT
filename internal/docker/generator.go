package docker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/harsh/shipit/internal/stack"
	"github.com/harsh/shipit/internal/utils"
	"go.uber.org/zap"
)

// Generator handles Dockerfile generation for different stacks
type Generator struct {
	logger *zap.SugaredLogger
}

// NewGenerator creates a new Dockerfile generator
func NewGenerator(logger *zap.SugaredLogger) *Generator {
	return &Generator{
		logger: logger,
	}
}

// GenerateOptions contains options for Dockerfile generation
type GenerateOptions struct {
	Port int
	Path string
}

// Generate creates a Dockerfile for the given stack type
func (g *Generator) Generate(repoPath string, stackType stack.Stack, opts *GenerateOptions) error {
	g.logger.Infow("Generating Dockerfile", "path", repoPath, "stack", stackType)

	// Check if directory exists
	if !utils.DirExists(repoPath) {
		return fmt.Errorf("directory does not exist: %s", repoPath)
	}

	// Check if stack is valid
	if !stackType.IsValid() {
		return fmt.Errorf("invalid stack type: %s", stackType)
	}

	// Check if stack requires Dockerfile generation
	if !stackType.RequiresDockerfile() {
		g.logger.Infow("Stack does not require Dockerfile generation", "stack", stackType)
		return nil
	}

	// Ensure opts has the path
	if opts == nil {
		opts = &GenerateOptions{Path: repoPath}
	} else if opts.Path == "" {
		opts.Path = repoPath
	}

	// Generate Dockerfile content based on stack type
	var content string
	var err error

	switch stackType {
	case stack.StackNode:
		content = g.generateNodeDockerfile(opts)
	case stack.StackJavaMaven:
		content = g.generateJavaMavenDockerfile(opts)
	case stack.StackJavaGradle:
		content = g.generateJavaGradleDockerfile(opts)
	case stack.StackPython:
		content = g.generatePythonDockerfile(opts)
	case stack.StackGo:
		content = g.generateGoDockerfile(opts)
	default:
		return fmt.Errorf("unsupported stack type for Dockerfile generation: %s", stackType)
	}

	// Write Dockerfile
	dockerfilePath := filepath.Join(repoPath, "Dockerfile")
	if err = utils.WriteFile(dockerfilePath, content); err != nil {
		return fmt.Errorf("failed to write Dockerfile: %w", err)
	}

	g.logger.Infow("Dockerfile generated successfully", "path", dockerfilePath, "stack", stackType)
	return nil
}

// generateNodeDockerfile generates a Dockerfile for Node.js applications
func (g *Generator) generateNodeDockerfile(opts *GenerateOptions) string {
	port := 3000
	if opts != nil && opts.Port > 0 {
		port = opts.Port
	}

	// Detect package manager (npm, pnpm, yarn)
	packageManager := g.detectPackageManager(opts.Path)

	// Detect the start command from package.json
	startCmd := g.detectNodeStartCommand(opts.Path, packageManager)
	hasBuildScript := g.hasBuildScript(opts.Path)

	// Generate Dockerfile based on package manager
	if packageManager == "pnpm" {
		buildStep := ""
		if hasBuildScript {
			buildStep = "\n# Build the application\nRUN pnpm run build\n"
		}
		return fmt.Sprintf(`FROM node:20

# Install pnpm globally
RUN npm install -g pnpm

WORKDIR /app

# Copy package files
COPY package.json pnpm-lock.yaml ./

# Install dependencies
RUN pnpm install --frozen-lockfile

# Copy source code
COPY . .
%s
EXPOSE %d

CMD %s
`, buildStep, port, startCmd)
	} else if packageManager == "yarn" {
		buildStep := ""
		if hasBuildScript {
			buildStep = "\n# Build the application\nRUN yarn run build\n"
		}
		return fmt.Sprintf(`FROM node:20

WORKDIR /app

# Copy package files
COPY package.json yarn.lock ./

# Install dependencies
RUN yarn install --frozen-lockfile

# Copy source code
COPY . .
%s
EXPOSE %d

CMD %s
`, buildStep, port, startCmd)
	}

	// Default: npm
	buildStep := ""
	if hasBuildScript {
		buildStep = "\n# Build the application\nRUN npm run build\n"
	}
	return fmt.Sprintf(`FROM node:20

WORKDIR /app
COPY package*.json ./

RUN npm install

COPY . .
%s
EXPOSE %d

CMD %s
`, buildStep, port, startCmd)
}

// detectPackageManager detects which package manager the project uses
func (g *Generator) detectPackageManager(projectPath string) string {
	// Check for pnpm-lock.yaml
	if utils.FileExists(filepath.Join(projectPath, "pnpm-lock.yaml")) {
		g.logger.Info("Detected pnpm package manager")
		return "pnpm"
	}

	// Check for yarn.lock
	if utils.FileExists(filepath.Join(projectPath, "yarn.lock")) {
		g.logger.Info("Detected yarn package manager")
		return "yarn"
	}

	// Check for package-lock.json or default to npm
	if utils.FileExists(filepath.Join(projectPath, "package-lock.json")) {
		g.logger.Info("Detected npm package manager")
		return "npm"
	}

	// Check package.json for packageManager field
	packageJSONPath := filepath.Join(projectPath, "package.json")
	data, err := os.ReadFile(packageJSONPath)
	if err == nil {
		var pkg struct {
			PackageManager string `json:"packageManager"`
		}
		if err := json.Unmarshal(data, &pkg); err == nil && pkg.PackageManager != "" {
			if strings.HasPrefix(pkg.PackageManager, "pnpm") {
				g.logger.Info("Detected pnpm from packageManager field")
				return "pnpm"
			} else if strings.HasPrefix(pkg.PackageManager, "yarn") {
				g.logger.Info("Detected yarn from packageManager field")
				return "yarn"
			}
		}
	}

	// Default to npm
	g.logger.Info("Using default npm package manager")
	return "npm"
}

// detectNodeStartCommand detects the correct start command for Node.js apps
func (g *Generator) detectNodeStartCommand(projectPath string, packageManager string) string {
	packageJSONPath := filepath.Join(projectPath, "package.json")

	// Read package.json
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		g.logger.Warn("Could not read package.json, using default start command")
		return fmt.Sprintf(`["%s", "start"]`, packageManager)
	}

	// Parse package.json
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		g.logger.Warn("Could not parse package.json, using default start command")
		return fmt.Sprintf(`["%s", "start"]`, packageManager)
	}

	// Check for common start commands in order of preference
	if _, hasStart := pkg.Scripts["start"]; hasStart {
		return fmt.Sprintf(`["%s", "start"]`, packageManager)
	}
	if _, hasDev := pkg.Scripts["dev"]; hasDev {
		return fmt.Sprintf(`["%s", "run", "dev"]`, packageManager)
	}
	if _, hasServe := pkg.Scripts["serve"]; hasServe {
		return fmt.Sprintf(`["%s", "run", "serve"]`, packageManager)
	}
	if _, hasPreview := pkg.Scripts["preview"]; hasPreview {
		// For Vite apps, use preview after build
		return fmt.Sprintf(`["%s", "run", "preview"]`, packageManager)
	}

	// Default fallback
	g.logger.Warn("No standard start command found in package.json, using start")
	return fmt.Sprintf(`["%s", "start"]`, packageManager)
}

// hasBuildScript checks if package.json has a build script
func (g *Generator) hasBuildScript(projectPath string) bool {
	packageJSONPath := filepath.Join(projectPath, "package.json")

	// Read package.json
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return false
	}

	// Parse package.json
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}

	// Check if build script exists
	_, hasBuild := pkg.Scripts["build"]
	return hasBuild
}

// generateJavaMavenDockerfile generates a Dockerfile for Java Maven applications
func (g *Generator) generateJavaMavenDockerfile(opts *GenerateOptions) string {
	port := 8080
	if opts != nil && opts.Port > 0 {
		port = opts.Port
	}

	return fmt.Sprintf(`FROM maven:3.9-eclipse-temurin-21 AS build

WORKDIR /app

# Copy pom.xml first for better caching
COPY pom.xml .
RUN mvn dependency:go-offline -B

# Copy source code
COPY src ./src

# Build the application
RUN mvn clean package -DskipTests

FROM eclipse-temurin:21-jre

WORKDIR /app

# Copy the built jar from build stage
COPY --from=build /app/target/*.jar app.jar

EXPOSE %d

# Run the application
ENTRYPOINT ["java", "-jar", "-Dserver.port=%d", "app.jar"]
`, port, port)
}

// generateJavaGradleDockerfile generates a Dockerfile for Java Gradle applications
func (g *Generator) generateJavaGradleDockerfile(opts *GenerateOptions) string {
	return `FROM gradle:8.5-jdk21 AS build

WORKDIR /app
COPY . .

RUN gradle build -x test --no-daemon

FROM eclipse-temurin:21

COPY --from=build /app/build/libs/*.jar app.jar

ENTRYPOINT ["java","-jar","app.jar"]
`
}

// generatePythonDockerfile generates a Dockerfile for Python applications
func (g *Generator) generatePythonDockerfile(opts *GenerateOptions) string {
	port := 8000
	if opts != nil && opts.Port > 0 {
		port = opts.Port
	}

	return fmt.Sprintf(`FROM python:3.11-slim

WORKDIR /app
COPY . .

RUN pip install --no-cache-dir -r requirements.txt

EXPOSE %d

CMD ["python", "app.py"]
`, port)
}

// generateGoDockerfile generates a Dockerfile for Go applications
func (g *Generator) generateGoDockerfile(opts *GenerateOptions) string {
	return `FROM golang:1.22-alpine AS build

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o main .

FROM alpine:latest

WORKDIR /app
COPY --from=build /app/main .

CMD ["./main"]
`
}

