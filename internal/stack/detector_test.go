package stack

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harsh/shipit/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDetector(t *testing.T) {
	logger := utils.GetLogger()
	detector := NewDetector(logger)

	assert.NotNil(t, detector)
	assert.NotNil(t, detector.logger)
}

func TestDetect(t *testing.T) {
	logger := utils.GetLogger()
	detector := NewDetector(logger)

	// Create a temporary directory for tests
	tmpDir, err := os.MkdirTemp("", "shipit-stack-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	tests := []struct {
		name           string
		setupFiles     []string
		expectedStack  Stack
		expectedFile   string
		hasDockerfile  bool
	}{
		{
			name:           "detect custom Dockerfile",
			setupFiles:     []string{"Dockerfile"},
			expectedStack:  StackCustom,
			expectedFile:   "Dockerfile",
			hasDockerfile:  true,
		},
		{
			name:           "detect Node.js via package.json",
			setupFiles:     []string{"package.json"},
			expectedStack:  StackNode,
			expectedFile:   "package.json",
			hasDockerfile:  false,
		},
		{
			name:           "detect Java Maven via pom.xml",
			setupFiles:     []string{"pom.xml"},
			expectedStack:  StackJavaMaven,
			expectedFile:   "pom.xml",
			hasDockerfile:  false,
		},
		{
			name:           "detect Java Gradle via build.gradle",
			setupFiles:     []string{"build.gradle"},
			expectedStack:  StackJavaGradle,
			expectedFile:   "build.gradle",
			hasDockerfile:  false,
		},
		{
			name:           "detect Java Gradle via build.gradle.kts",
			setupFiles:     []string{"build.gradle.kts"},
			expectedStack:  StackJavaGradle,
			expectedFile:   "build.gradle.kts",
			hasDockerfile:  false,
		},
		{
			name:           "detect Python via requirements.txt",
			setupFiles:     []string{"requirements.txt"},
			expectedStack:  StackPython,
			expectedFile:   "requirements.txt",
			hasDockerfile:  false,
		},
		{
			name:           "detect Go via go.mod",
			setupFiles:     []string{"go.mod"},
			expectedStack:  StackGo,
			expectedFile:   "go.mod",
			hasDockerfile:  false,
		},
		{
			name:           "unknown stack when no files present",
			setupFiles:     []string{},
			expectedStack:  StackUnknown,
			expectedFile:   "",
			hasDockerfile:  false,
		},
		{
			name:           "Dockerfile takes priority over package.json",
			setupFiles:     []string{"Dockerfile", "package.json"},
			expectedStack:  StackCustom,
			expectedFile:   "Dockerfile",
			hasDockerfile:  true,
		},
		{
			name:           "package.json takes priority over pom.xml",
			setupFiles:     []string{"package.json", "pom.xml"},
			expectedStack:  StackNode,
			expectedFile:   "package.json",
			hasDockerfile:  false,
		},
		{
			name:           "pom.xml takes priority over build.gradle",
			setupFiles:     []string{"pom.xml", "build.gradle"},
			expectedStack:  StackJavaMaven,
			expectedFile:   "pom.xml",
			hasDockerfile:  false,
		},
		{
			name:           "build.gradle takes priority over requirements.txt",
			setupFiles:     []string{"build.gradle", "requirements.txt"},
			expectedStack:  StackJavaGradle,
			expectedFile:   "build.gradle",
			hasDockerfile:  false,
		},
		{
			name:           "requirements.txt takes priority over go.mod",
			setupFiles:     []string{"requirements.txt", "go.mod"},
			expectedStack:  StackPython,
			expectedFile:   "requirements.txt",
			hasDockerfile:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a subdirectory for this test
			testDir := filepath.Join(tmpDir, tt.name)
			err := os.MkdirAll(testDir, 0755)
			require.NoError(t, err)

			// Create the setup files
			for _, file := range tt.setupFiles {
				filePath := filepath.Join(testDir, file)
				err := os.WriteFile(filePath, []byte("test content"), 0644)
				require.NoError(t, err)
			}

			// Run detection
			result, err := detector.Detect(testDir)
			require.NoError(t, err)
			require.NotNil(t, result)

			// Verify results
			assert.Equal(t, tt.expectedStack, result.Stack, "Stack type mismatch")
			assert.Equal(t, tt.expectedFile, result.DetectedFile, "Detected file mismatch")
			assert.Equal(t, tt.hasDockerfile, result.HasDockerfile, "HasDockerfile mismatch")
		})
	}
}

func TestDetectNonexistentDirectory(t *testing.T) {
	logger := utils.GetLogger()
	detector := NewDetector(logger)

	result, err := detector.Detect("/nonexistent/path")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "directory does not exist")
}

func TestStackString(t *testing.T) {
	tests := []struct {
		stack    Stack
		expected string
	}{
		{StackNode, "node"},
		{StackJavaMaven, "java-maven"},
		{StackJavaGradle, "java-gradle"},
		{StackPython, "python"},
		{StackGo, "go"},
		{StackCustom, "custom"},
		{StackUnknown, "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.stack.String())
		})
	}
}

func TestStackIsValid(t *testing.T) {
	tests := []struct {
		stack    Stack
		expected bool
	}{
		{StackNode, true},
		{StackJavaMaven, true},
		{StackJavaGradle, true},
		{StackPython, true},
		{StackGo, true},
		{StackCustom, true},
		{StackUnknown, false},
	}

	for _, tt := range tests {
		t.Run(tt.stack.String(), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.stack.IsValid())
		})
	}
}

func TestStackRequiresDockerfile(t *testing.T) {
	tests := []struct {
		stack    Stack
		expected bool
	}{
		{StackNode, true},
		{StackJavaMaven, true},
		{StackJavaGradle, true},
		{StackPython, true},
		{StackGo, true},
		{StackCustom, false},
		{StackUnknown, false},
	}

	for _, tt := range tests {
		t.Run(tt.stack.String(), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.stack.RequiresDockerfile())
		})
	}
}

