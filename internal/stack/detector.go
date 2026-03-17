package stack

import (
	"fmt"
	"path/filepath"

	"github.com/harsh/shipit/internal/utils"
	"go.uber.org/zap"
)

// Stack represents the detected application stack type
type Stack string

const (
	// StackNode represents Node.js/React applications
	StackNode Stack = "node"
	
	// StackJavaMaven represents Java Maven applications
	StackJavaMaven Stack = "java-maven"
	
	// StackJavaGradle represents Java Gradle applications
	StackJavaGradle Stack = "java-gradle"
	
	// StackPython represents Python applications
	StackPython Stack = "python"
	
	// StackGo represents Go applications
	StackGo Stack = "go"
	
	// StackCustom represents applications with custom Dockerfile
	StackCustom Stack = "custom"
	
	// StackUnknown represents undetected stack
	StackUnknown Stack = "unknown"
)

// Detector handles stack detection for repositories
type Detector struct {
	logger *zap.SugaredLogger
}

// NewDetector creates a new stack detector
func NewDetector(logger *zap.SugaredLogger) *Detector {
	return &Detector{
		logger: logger,
	}
}

// DetectionResult contains the detected stack and related information
type DetectionResult struct {
	Stack        Stack
	DetectedFile string
	HasDockerfile bool
}

// Detect identifies the application stack type based on files in the directory
func (d *Detector) Detect(repoPath string) (*DetectionResult, error) {
	d.logger.Infow("Detecting stack type", "path", repoPath)

	// Check if directory exists
	if !utils.DirExists(repoPath) {
		return nil, fmt.Errorf("directory does not exist: %s", repoPath)
	}

	result := &DetectionResult{
		Stack:        StackUnknown,
		DetectedFile: "",
		HasDockerfile: false,
	}

	// Priority 1: Check for Dockerfile (highest priority)
	dockerfilePath := filepath.Join(repoPath, "Dockerfile")
	if utils.FileExists(dockerfilePath) {
		d.logger.Infow("Dockerfile found, using custom stack", "path", dockerfilePath)
		result.Stack = StackCustom
		result.DetectedFile = "Dockerfile"
		result.HasDockerfile = true
		return result, nil
	}

	// Priority 2: Check for package.json (Node.js/React)
	packageJsonPath := filepath.Join(repoPath, "package.json")
	if utils.FileExists(packageJsonPath) {
		d.logger.Infow("package.json found, detected Node.js stack", "path", packageJsonPath)
		result.Stack = StackNode
		result.DetectedFile = "package.json"
		return result, nil
	}

	// Priority 3: Check for pom.xml (Java Maven)
	pomXmlPath := filepath.Join(repoPath, "pom.xml")
	if utils.FileExists(pomXmlPath) {
		d.logger.Infow("pom.xml found, detected Java Maven stack", "path", pomXmlPath)
		result.Stack = StackJavaMaven
		result.DetectedFile = "pom.xml"
		return result, nil
	}

	// Priority 4: Check for build.gradle (Java Gradle)
	buildGradlePath := filepath.Join(repoPath, "build.gradle")
	buildGradleKtsPath := filepath.Join(repoPath, "build.gradle.kts")
	if utils.FileExists(buildGradlePath) || utils.FileExists(buildGradleKtsPath) {
		detectedFile := "build.gradle"
		if utils.FileExists(buildGradleKtsPath) {
			detectedFile = "build.gradle.kts"
		}
		d.logger.Infow("Gradle build file found, detected Java Gradle stack", "file", detectedFile)
		result.Stack = StackJavaGradle
		result.DetectedFile = detectedFile
		return result, nil
	}

	// Priority 5: Check for requirements.txt (Python)
	requirementsTxtPath := filepath.Join(repoPath, "requirements.txt")
	if utils.FileExists(requirementsTxtPath) {
		d.logger.Infow("requirements.txt found, detected Python stack", "path", requirementsTxtPath)
		result.Stack = StackPython
		result.DetectedFile = "requirements.txt"
		return result, nil
	}

	// Priority 6: Check for go.mod (Go)
	goModPath := filepath.Join(repoPath, "go.mod")
	if utils.FileExists(goModPath) {
		d.logger.Infow("go.mod found, detected Go stack", "path", goModPath)
		result.Stack = StackGo
		result.DetectedFile = "go.mod"
		return result, nil
	}

	// No stack detected
	d.logger.Warnw("Could not detect stack type", "path", repoPath)
	return result, nil
}

// String returns the string representation of the stack
func (s Stack) String() string {
	return string(s)
}

// IsValid checks if the stack is a valid detected stack (not unknown)
func (s Stack) IsValid() bool {
	return s != StackUnknown
}

// RequiresDockerfile returns true if the stack needs a generated Dockerfile
func (s Stack) RequiresDockerfile() bool {
	return s != StackCustom && s != StackUnknown
}

