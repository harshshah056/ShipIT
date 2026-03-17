package repo

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/harsh/shipit/internal/utils"
	"go.uber.org/zap"
)

// Manager handles repository operations
type Manager struct {
	logger *zap.SugaredLogger
}

// NewManager creates a new repository manager
func NewManager(logger *zap.SugaredLogger) *Manager {
	return &Manager{
		logger: logger,
	}
}

// CloneRepository clones a git repository to the specified destination
func (m *Manager) CloneRepository(repoURL, destination string) error {
	m.logger.Info("Cloning repository", "repo", repoURL, "destination", destination)

	// Check if destination already exists
	if utils.DirExists(destination) {
		m.logger.Warn("Destination directory already exists, skipping clone", "destination", destination)
		return nil
	}

	// Ensure parent directory exists
	parentDir := filepath.Dir(destination)
	if err := utils.EnsureDir(parentDir); err != nil {
		return fmt.Errorf("failed to create parent directory: %w", err)
	}

	// Clone the repository
	result := utils.ExecCommand("git", "clone", repoURL, destination)
	if result.Error != nil {
		return fmt.Errorf("failed to clone repository: %w (stderr: %s)", result.Error, result.Stderr)
	}

	m.logger.Info("Repository cloned successfully", "repo", repoURL)
	return nil
}

// CheckoutBranch checks out a specific branch in the repository
func (m *Manager) CheckoutBranch(repoPath, branch string) error {
	if branch == "" {
		m.logger.Debug("No branch specified, using default branch")
		return nil
	}

	m.logger.Info("Checking out branch", "path", repoPath, "branch", branch)

	// First, fetch all branches to ensure the branch exists
	result := utils.ExecCommandInDir(repoPath, "git", "fetch", "--all")
	if result.Error != nil {
		return fmt.Errorf("failed to fetch branches: %w (stderr: %s)", result.Error, result.Stderr)
	}

	// Checkout the specified branch
	result = utils.ExecCommandInDir(repoPath, "git", "checkout", branch)
	if result.Error != nil {
		// Try checking out as remote branch
		result = utils.ExecCommandInDir(repoPath, "git", "checkout", "-b", branch, "origin/"+branch)
		if result.Error != nil {
			return fmt.Errorf("failed to checkout branch %s: %w (stderr: %s)", branch, result.Error, result.Stderr)
		}
	}

	m.logger.Info("Branch checked out successfully", "branch", branch)
	return nil
}

// PullRepository pulls the latest changes from the remote repository
func (m *Manager) PullRepository(repoPath string) error {
	m.logger.Info("Pulling latest changes", "path", repoPath)

	// Check if directory exists
	if !utils.DirExists(repoPath) {
		return fmt.Errorf("repository directory does not exist: %s", repoPath)
	}

	// Check if it's a git repository
	gitDir := filepath.Join(repoPath, ".git")
	if !utils.DirExists(gitDir) {
		return fmt.Errorf("not a git repository: %s", repoPath)
	}

	// Pull latest changes
	result := utils.ExecCommandInDir(repoPath, "git", "pull")
	if result.Error != nil {
		return fmt.Errorf("failed to pull repository: %w (stderr: %s)", result.Error, result.Stderr)
	}

	m.logger.Info("Repository updated successfully", "path", repoPath)
	return nil
}

// GetCurrentCommit returns the current commit hash of the repository
func (m *Manager) GetCurrentCommit(repoPath string) (string, error) {
	// Check if directory exists
	if !utils.DirExists(repoPath) {
		return "", fmt.Errorf("repository directory does not exist: %s", repoPath)
	}

	// Get current commit hash
	result := utils.ExecCommandInDir(repoPath, "git", "rev-parse", "HEAD")
	if result.Error != nil {
		return "", fmt.Errorf("failed to get current commit: %w", result.Error)
	}

	commit := strings.TrimSpace(result.Stdout)
	return commit, nil
}

// GetCurrentBranch returns the current branch name of the repository
func (m *Manager) GetCurrentBranch(repoPath string) (string, error) {
	// Check if directory exists
	if !utils.DirExists(repoPath) {
		return "", fmt.Errorf("repository directory does not exist: %s", repoPath)
	}

	// Get current branch name
	result := utils.ExecCommandInDir(repoPath, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if result.Error != nil {
		return "", fmt.Errorf("failed to get current branch: %w", result.Error)
	}

	branch := strings.TrimSpace(result.Stdout)
	return branch, nil
}

// ValidateRepository checks if a repository URL is accessible
func (m *Manager) ValidateRepository(repoURL string) error {
	m.logger.Info("Validating repository", "repo", repoURL)

	// Use git ls-remote to check if repository is accessible
	result := utils.ExecCommand("git", "ls-remote", repoURL)
	if result.Error != nil {
		return fmt.Errorf("repository not accessible: %w (stderr: %s)", result.Error, result.Stderr)
	}

	m.logger.Info("Repository is accessible", "repo", repoURL)
	return nil
}

// CloneOrPull clones a repository if it doesn't exist, or pulls if it does
func (m *Manager) CloneOrPull(repoURL, destination string) error {
	if utils.DirExists(destination) {
		// Repository exists, pull latest changes
		m.logger.Info("Repository exists, pulling latest changes", "path", destination)
		return m.PullRepository(destination)
	}

	// Repository doesn't exist, clone it
	m.logger.Info("Repository doesn't exist, cloning", "repo", repoURL)
	return m.CloneRepository(repoURL, destination)
}

// IsGitRepository checks if a directory is a git repository
func (m *Manager) IsGitRepository(path string) bool {
	gitDir := filepath.Join(path, ".git")
	return utils.DirExists(gitDir)
}

// GetRemoteURL returns the remote URL of a git repository
func (m *Manager) GetRemoteURL(repoPath string) (string, error) {
	if !m.IsGitRepository(repoPath) {
		return "", fmt.Errorf("not a git repository: %s", repoPath)
	}

	result := utils.ExecCommandInDir(repoPath, "git", "config", "--get", "remote.origin.url")
	if result.Error != nil {
		return "", fmt.Errorf("failed to get remote URL: %w", result.Error)
	}

	return strings.TrimSpace(result.Stdout), nil
}

