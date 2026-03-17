package repo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harsh/shipit/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewManager(t *testing.T) {
	logger := utils.GetLogger()
	manager := NewManager(logger)

	assert.NotNil(t, manager)
	assert.NotNil(t, manager.logger)
}

func TestIsGitRepository(t *testing.T) {
	logger := utils.GetLogger()
	manager := NewManager(logger)

	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "shipit-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	tests := []struct {
		name     string
		setup    func() string
		expected bool
	}{
		{
			name: "valid git repository",
			setup: func() string {
				repoDir := filepath.Join(tmpDir, "valid-repo")
				os.MkdirAll(filepath.Join(repoDir, ".git"), 0755)
				return repoDir
			},
			expected: true,
		},
		{
			name: "not a git repository",
			setup: func() string {
				repoDir := filepath.Join(tmpDir, "not-repo")
				os.MkdirAll(repoDir, 0755)
				return repoDir
			},
			expected: false,
		},
		{
			name: "nonexistent directory",
			setup: func() string {
				return filepath.Join(tmpDir, "nonexistent")
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setup()
			result := manager.IsGitRepository(path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetCurrentCommit(t *testing.T) {
	logger := utils.GetLogger()
	manager := NewManager(logger)

	t.Run("nonexistent directory", func(t *testing.T) {
		_, err := manager.GetCurrentCommit("/nonexistent/path")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
	})

	t.Run("not a git repository", func(t *testing.T) {
		tmpDir, err := os.MkdirTemp("", "shipit-test-*")
		require.NoError(t, err)
		defer os.RemoveAll(tmpDir)

		_, err = manager.GetCurrentCommit(tmpDir)
		assert.Error(t, err)
	})
}

func TestGetCurrentBranch(t *testing.T) {
	logger := utils.GetLogger()
	manager := NewManager(logger)

	t.Run("nonexistent directory", func(t *testing.T) {
		_, err := manager.GetCurrentBranch("/nonexistent/path")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
	})

	t.Run("not a git repository", func(t *testing.T) {
		tmpDir, err := os.MkdirTemp("", "shipit-test-*")
		require.NoError(t, err)
		defer os.RemoveAll(tmpDir)

		_, err = manager.GetCurrentBranch(tmpDir)
		assert.Error(t, err)
	})
}

func TestGetRemoteURL(t *testing.T) {
	logger := utils.GetLogger()
	manager := NewManager(logger)

	t.Run("not a git repository", func(t *testing.T) {
		tmpDir, err := os.MkdirTemp("", "shipit-test-*")
		require.NoError(t, err)
		defer os.RemoveAll(tmpDir)

		_, err = manager.GetRemoteURL(tmpDir)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not a git repository")
	})
}

func TestPullRepository(t *testing.T) {
	logger := utils.GetLogger()
	manager := NewManager(logger)

	t.Run("nonexistent directory", func(t *testing.T) {
		err := manager.PullRepository("/nonexistent/path")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
	})

	t.Run("not a git repository", func(t *testing.T) {
		tmpDir, err := os.MkdirTemp("", "shipit-test-*")
		require.NoError(t, err)
		defer os.RemoveAll(tmpDir)

		err = manager.PullRepository(tmpDir)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not a git repository")
	})
}

func TestCloneRepository(t *testing.T) {
	logger := utils.GetLogger()
	manager := NewManager(logger)

	t.Run("destination already exists", func(t *testing.T) {
		tmpDir, err := os.MkdirTemp("", "shipit-test-*")
		require.NoError(t, err)
		defer os.RemoveAll(tmpDir)

		// Create destination directory
		destDir := filepath.Join(tmpDir, "existing")
		err = os.MkdirAll(destDir, 0755)
		require.NoError(t, err)

		// Should skip clone if destination exists
		err = manager.CloneRepository("https://example.com/repo.git", destDir)
		assert.NoError(t, err)
	})
}

