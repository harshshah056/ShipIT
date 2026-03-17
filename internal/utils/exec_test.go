package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecCommand(t *testing.T) {
	tests := []struct {
		name       string
		command    string
		args       []string
		wantErr    bool
		checkStdout func(t *testing.T, stdout string)
	}{
		{
			name:    "simple echo command",
			command: "echo",
			args:    []string{"hello", "world"},
			wantErr: false,
			checkStdout: func(t *testing.T, stdout string) {
				assert.Equal(t, "hello world", stdout)
			},
		},
		{
			name:    "pwd command",
			command: "pwd",
			args:    []string{},
			wantErr: false,
			checkStdout: func(t *testing.T, stdout string) {
				assert.NotEmpty(t, stdout)
			},
		},
		{
			name:    "ls command",
			command: "ls",
			args:    []string{"-la", "/tmp"},
			wantErr: false,
			checkStdout: func(t *testing.T, stdout string) {
				assert.Contains(t, stdout, "total")
			},
		},
		{
			name:    "command not found",
			command: "nonexistentcommand12345",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "command with error exit code",
			command: "ls",
			args:    []string{"/nonexistent/directory/path"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExecCommand(tt.command, tt.args...)

			if tt.wantErr {
				assert.Error(t, result.Error)
				assert.NotEqual(t, 0, result.ExitCode)
			} else {
				assert.NoError(t, result.Error)
				assert.Equal(t, 0, result.ExitCode)
				if tt.checkStdout != nil {
					tt.checkStdout(t, result.Stdout)
				}
			}
		})
	}
}

func TestExecCommandInDir(t *testing.T) {
	// Create a temporary directory
	tmpDir := t.TempDir()

	// Create a test file in the directory
	testFile := filepath.Join(tmpDir, "test.txt")
	err := os.WriteFile(testFile, []byte("test content"), 0644)
	require.NoError(t, err)

	// Execute ls in the temp directory
	result := ExecCommandInDir(tmpDir, "ls", "-1")
	assert.NoError(t, result.Error)
	assert.Equal(t, 0, result.ExitCode)
	assert.Contains(t, result.Stdout, "test.txt")
}

func TestExecCommandInDirInvalidDir(t *testing.T) {
	result := ExecCommandInDir("/nonexistent/directory", "ls")
	assert.Error(t, result.Error)
}

func TestMustExec(t *testing.T) {
	// Test successful command
	output := MustExec("echo", "test")
	assert.Equal(t, "test", output)

	// Test failing command should panic
	assert.Panics(t, func() {
		MustExec("ls", "/nonexistent/path")
	})
}

func TestExecResultStructure(t *testing.T) {
	result := ExecCommand("echo", "test")
	
	assert.NotNil(t, result)
	assert.Equal(t, "test", result.Stdout)
	assert.Equal(t, "", result.Stderr)
	assert.Equal(t, 0, result.ExitCode)
	assert.NoError(t, result.Error)
}

func TestExecCommandWithStderr(t *testing.T) {
	// Use a command that writes to stderr
	result := ExecCommand("sh", "-c", "echo 'error message' >&2")
	
	assert.NoError(t, result.Error)
	assert.Equal(t, 0, result.ExitCode)
	assert.Equal(t, "", result.Stdout)
	assert.Equal(t, "error message", result.Stderr)
}

func TestExecCommandMultipleArgs(t *testing.T) {
	result := ExecCommand("printf", "%s %s %s", "one", "two", "three")
	
	assert.NoError(t, result.Error)
	assert.Equal(t, "one two three", result.Stdout)
}

