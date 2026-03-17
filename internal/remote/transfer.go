package remote

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"go.uber.org/zap"

	"github.com/harsh/shipit/internal/utils"
)

// FileTransfer handles file transfers to remote servers
type FileTransfer struct {
	client     *ssh.Client
	sftpClient *sftp.Client
	logger     *zap.SugaredLogger
}

// NewFileTransfer creates a new file transfer handler
func NewFileTransfer(client *ssh.Client) (*FileTransfer, error) {
	// Create SFTP client
	sftpClient, err := sftp.NewClient(client)
	if err != nil {
		return nil, fmt.Errorf("failed to create SFTP client: %w", err)
	}

	return &FileTransfer{
		client:     client,
		sftpClient: sftpClient,
		logger:     utils.GetLogger(),
	}, nil
}

// TransferFile transfers a single file to the remote server
func (ft *FileTransfer) TransferFile(localPath, remotePath string) error {
	ft.logger.Info("📤 Transferring file", "local", localPath, "remote", remotePath)

	// Open local file
	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file %s: %w", localPath, err)
	}
	defer localFile.Close()

	// Create remote file
	remoteFile, err := ft.sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file %s: %w", remotePath, err)
	}
	defer remoteFile.Close()

	// Copy file content
	bytes, err := io.Copy(remoteFile, localFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	ft.logger.Info("✅ File transferred", "bytes", bytes)
	return nil
}

// TransferDirectory transfers a directory recursively to the remote server
func (ft *FileTransfer) TransferDirectory(localDir, remoteDir string) error {
	ft.logger.Info("📤 Transferring directory", "local", localDir, "remote", remoteDir)

	// Create remote directory
	if err := ft.sftpClient.MkdirAll(remoteDir); err != nil {
		return fmt.Errorf("failed to create remote directory %s: %w", remoteDir, err)
	}

	// Walk through local directory
	return filepath.Walk(localDir, func(localPath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate relative path
		relPath, err := filepath.Rel(localDir, localPath)
		if err != nil {
			return err
		}

		remotePath := filepath.Join(remoteDir, relPath)

		if info.IsDir() {
			// Create directory on remote
			return ft.sftpClient.MkdirAll(remotePath)
		}

		// Transfer file
		return ft.TransferFile(localPath, remotePath)
	})
}

// WriteFile writes content directly to a remote file
func (ft *FileTransfer) WriteFile(remotePath string, content []byte) error {
	ft.logger.Info("📝 Writing file to remote", "path", remotePath)

	// Create remote file
	remoteFile, err := ft.sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file %s: %w", remotePath, err)
	}
	defer remoteFile.Close()

	// Write content
	_, err = remoteFile.Write(content)
	if err != nil {
		return fmt.Errorf("failed to write to remote file: %w", err)
	}

	ft.logger.Info("✅ File written", "bytes", len(content))
	return nil
}

// ReadFile reads content from a remote file
func (ft *FileTransfer) ReadFile(remotePath string) ([]byte, error) {
	ft.logger.Info("📥 Reading file from remote", "path", remotePath)

	// Open remote file
	remoteFile, err := ft.sftpClient.Open(remotePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open remote file %s: %w", remotePath, err)
	}
	defer remoteFile.Close()

	// Read content
	content, err := io.ReadAll(remoteFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read remote file: %w", err)
	}

	ft.logger.Info("✅ File read", "bytes", len(content))
	return content, nil
}

// FileExists checks if a file exists on the remote server
func (ft *FileTransfer) FileExists(remotePath string) (bool, error) {
	_, err := ft.sftpClient.Stat(remotePath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// Close closes the SFTP client
func (ft *FileTransfer) Close() error {
	if ft.sftpClient != nil {
		ft.logger.Info("🔌 Closing SFTP connection")
		return ft.sftpClient.Close()
	}
	return nil
}

