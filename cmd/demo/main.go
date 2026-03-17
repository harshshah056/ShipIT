package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/harsh/shipit/internal/config"
	"github.com/harsh/shipit/internal/docker"
	"github.com/harsh/shipit/internal/repo"
	"github.com/harsh/shipit/internal/stack"
	"github.com/harsh/shipit/internal/utils"
)

func main() {
	logger := utils.GetLogger()

	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║              ShipIt - Phase 1-5 Demo                        ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Phase 1 & 2: Configuration Parsing and Validation
	fmt.Println("📋 PHASE 1-2: Configuration Parsing & Validation")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	configPath := "examples/fullstack.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := config.ParseConfig(configPath)
	if err != nil {
		logger.Errorw("Failed to parse config", "error", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Parsed configuration: %s\n", configPath)
	fmt.Printf("   Project: %s\n", cfg.ProjectName)
	fmt.Printf("   Domain: %s\n", cfg.Domain)

	if cfg.Frontend != nil {
		fmt.Printf("   Frontend: %s (port %d)\n", cfg.Frontend.Repo, cfg.Frontend.Port)
	}
	if cfg.Backend != nil {
		fmt.Printf("   Backend: %s (port %d)\n", cfg.Backend.Repo, cfg.Backend.Port)
	}
	if cfg.Database != nil && cfg.Database.Enabled {
		fmt.Printf("   Database: %s (user: %s)\n", cfg.Database.DBName, cfg.Database.DBUser)
	}

	// Skip repository validation in demo mode
	fmt.Println("✅ Configuration structure validated")
	fmt.Println("   (Skipping repository validation in demo mode)")
	fmt.Println()

	// Phase 3: Repository Manager
	fmt.Println("📦 PHASE 3: Repository Management")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	repoManager := repo.NewManager(logger)
	fmt.Println("✅ Repository manager initialized")
	fmt.Println("   Note: Actual cloning skipped in demo mode")
	fmt.Println()

	// Create demo workspace
	demoWorkspace := filepath.Join(os.TempDir(), "shipit-demo")
	// Clean up old demo workspace if exists
	os.RemoveAll(demoWorkspace)
	err = utils.EnsureDir(demoWorkspace)
	if err != nil {
		logger.Errorw("Failed to create demo workspace", "error", err)
		os.Exit(1)
	}
	// Don't defer cleanup - keep files for inspection

	fmt.Printf("📁 Demo workspace: %s\n", demoWorkspace)
	fmt.Println()

	// Phase 4 & 5: Stack Detection and Dockerfile Generation
	fmt.Println("🔍 PHASE 4-5: Stack Detection & Dockerfile Generation")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	detector := stack.NewDetector(logger)
	generator := docker.NewGenerator(logger)

	// Demo all stack types
	demoStacks := []struct {
		name      string
		stackType stack.Stack
		file      string
		port      int
	}{
		{"Node.js", stack.StackNode, "package.json", 3000},
		{"Java Maven", stack.StackJavaMaven, "pom.xml", 8080},
		{"Java Gradle", stack.StackJavaGradle, "build.gradle", 8080},
		{"Python", stack.StackPython, "requirements.txt", 8000},
		{"Go", stack.StackGo, "go.mod", 8080},
	}

	for i, demo := range demoStacks {
		fmt.Printf("\n%d. %s Application\n", i+1, demo.name)
		fmt.Println("   " + "─────────────────────────────────────────")

		// Create demo directory
		demoDir := filepath.Join(demoWorkspace, demo.name)
		err = utils.EnsureDir(demoDir)
		if err != nil {
			logger.Errorw("Failed to create demo directory", "error", err)
			continue
		}

		// Create manifest file
		manifestPath := filepath.Join(demoDir, demo.file)
		err = utils.WriteFile(manifestPath, "# Demo manifest file")
		if err != nil {
			logger.Errorw("Failed to create manifest file", "error", err)
			continue
		}

		// Detect stack
		result, err := detector.Detect(demoDir)
		if err != nil {
			logger.Errorw("Stack detection failed", "error", err)
			continue
		}

		fmt.Printf("   ✅ Detected: %s (via %s)\n", result.Stack, result.DetectedFile)

		// Generate Dockerfile
		opts := &docker.GenerateOptions{Port: demo.port}
		err = generator.Generate(demoDir, demo.stackType, opts)
		if err != nil {
			logger.Errorw("Dockerfile generation failed", "error", err)
			continue
		}

		dockerfilePath := filepath.Join(demoDir, "Dockerfile")
		fmt.Printf("   ✅ Generated: %s\n", dockerfilePath)

		// Show first few lines of Dockerfile
		content, err := utils.ReadFile(dockerfilePath)
		if err == nil {
			lines := getFirstLines(content, 3)
			fmt.Println("   Preview:")
			for _, line := range lines {
				fmt.Printf("      %s\n", line)
			}
		}
	}

	// Show full Dockerfiles
	fmt.Println()
	fmt.Println("📄 GENERATED DOCKERFILES - FULL CONTENT")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()

	for _, demo := range demoStacks {
		demoDir := filepath.Join(demoWorkspace, demo.name)
		dockerfilePath := filepath.Join(demoDir, "Dockerfile")

		if utils.FileExists(dockerfilePath) {
			fmt.Printf("┌─────────────────────────────────────────────────────────────┐\n")
			fmt.Printf("│ %s - Dockerfile\n", demo.name)
			fmt.Printf("└─────────────────────────────────────────────────────────────┘\n")

			content, err := utils.ReadFile(dockerfilePath)
			if err == nil {
				fmt.Println(content)
			}
			fmt.Println()
		}
	}

	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Demo Complete! ✅                         ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("📁 Generated files are in: %s\n", demoWorkspace)
	fmt.Println("   Files will persist until next demo run.")
	fmt.Println()

	_ = repoManager // Use the variable to avoid unused warning
}

func getFirstLines(content string, n int) []string {
	lines := []string{}
	current := ""
	count := 0

	for _, ch := range content {
		if ch == '\n' {
			lines = append(lines, current)
			current = ""
			count++
			if count >= n {
				break
			}
		} else {
			current += string(ch)
		}
	}

	if current != "" && count < n {
		lines = append(lines, current)
	}

	return lines
}

