package repo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harsh/shipit/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests require network access and a valid git repository
// Run with: go test -v -tags=integration ./internal/repo/...

func TestCloneRepositoryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	logger := utils.GetLogger()
	manager := NewManager(logger)

	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "shipit-integration-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	t.Run("clone public repository", func(t *testing.T) {
		// Use a small public repository for testing
		repoURL := "https://github.com/octocat/Hello-World.git"
		destination := filepath.Join(tmpDir, "hello-world")

		err := manager.CloneRepository(repoURL, destination)
		assert.NoError(t, err)

		// Verify repository was cloned
		assert.True(t, manager.IsGitRepository(destination))

		// Verify we can get commit hash
		commit, err := manager.GetCurrentCommit(destination)
		assert.NoError(t, err)
		assert.NotEmpty(t, commit)
		assert.Len(t, commit, 40) // Git commit hash is 40 characters

		// Verify we can get branch name
		branch, err := manager.GetCurrentBranch(destination)
		assert.NoError(t, err)
		assert.NotEmpty(t, branch)

		// Verify we can get remote URL
		remoteURL, err := manager.GetRemoteURL(destination)
		assert.NoError(t, err)
		assert.Contains(t, remoteURL, "Hello-World")
	})

	t.Run("clone invalid repository", func(t *testing.T) {
		repoURL := "https://github.com/nonexistent/invalid-repo-12345.git"
		destination := filepath.Join(tmpDir, "invalid-repo")

		err := manager.CloneRepository(repoURL, destination)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to clone repository")
	})
}

func TestPullRepositoryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	logger := utils.GetLogger()
	manager := NewManager(logger)

	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "shipit-integration-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	t.Run("pull existing repository", func(t *testing.T) {
		// Clone a repository first
		repoURL := "https://github.com/octocat/Hello-World.git"
		destination := filepath.Join(tmpDir, "hello-world-pull")

		err := manager.CloneRepository(repoURL, destination)
		require.NoError(t, err)

		// Now pull latest changes
		err = manager.PullRepository(destination)
		assert.NoError(t, err)
	})
}

func TestCloneOrPullIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	logger := utils.GetLogger()
	manager := NewManager(logger)

	// Create a temporary directory
	tmpDir, err := os.MkdirTemp("", "shipit-integration-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	repoURL := "https://github.com/octocat/Hello-World.git"
	destination := filepath.Join(tmpDir, "hello-world-clone-or-pull")

	t.Run("first call clones", func(t *testing.T) {
		err := manager.CloneOrPull(repoURL, destination)
		assert.NoError(t, err)
		assert.True(t, manager.IsGitRepository(destination))
	})

	t.Run("second call pulls", func(t *testing.T) {
		err := manager.CloneOrPull(repoURL, destination)
		assert.NoError(t, err)
		assert.True(t, manager.IsGitRepository(destination))
	})
}

func TestValidateRepositoryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	logger := utils.GetLogger()
	manager := NewManager(logger)

	tests := []struct {
		name    string
		repoURL string
		wantErr bool
	}{
		{
			name:    "valid public HTTPS repository",
			repoURL: "https://github.com/octocat/Hello-World.git",
			wantErr: false,
		},
		{
			name:    "invalid repository",
			repoURL: "https://github.com/nonexistent/invalid-repo-12345.git",
			wantErr: true,
		},
		{
			name:    "invalid URL format",
			repoURL: "not-a-valid-url",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := manager.ValidateRepository(tt.repoURL)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

