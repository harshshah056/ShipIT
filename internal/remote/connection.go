package remote

import (
	"fmt"
	"net"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"go.uber.org/zap"

	"github.com/harsh/shipit/internal/config"
	"github.com/harsh/shipit/internal/utils"
)

// ConnectionManager manages SSH connections to remote servers
type ConnectionManager struct {
	config *config.RemoteConfig
	client *ssh.Client
	logger *zap.SugaredLogger
}

// NewConnectionManager creates a new connection manager
func NewConnectionManager(cfg *config.RemoteConfig) *ConnectionManager {
	return &ConnectionManager{
		config: cfg,
		logger: utils.GetLogger(),
	}
}

// Connect establishes SSH connection to the remote server
func (cm *ConnectionManager) Connect() error {
	cm.logger.Info("🔌 Connecting to remote server", "host", cm.config.Host, "user", cm.config.User)

	// Create SSH client config based on auth method
	sshConfig, err := cm.createSSHConfig()
	if err != nil {
		return fmt.Errorf("failed to create SSH config: %w", err)
	}

	// Set default port if not specified
	port := cm.config.Port
	if port == 0 {
		port = 22
	}

	// Connect to remote server
	address := fmt.Sprintf("%s:%d", cm.config.Host, port)
	client, err := ssh.Dial("tcp", address, sshConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", address, err)
	}

	cm.client = client
	cm.logger.Info("✅ Connected to remote server successfully")

	return nil
}

// createSSHConfig creates SSH client configuration based on auth method
func (cm *ConnectionManager) createSSHConfig() (*ssh.ClientConfig, error) {
	var authMethods []ssh.AuthMethod

	switch cm.config.AuthMethod {
	case "ssh_key":
		auth, err := cm.createKeyAuth()
		if err != nil {
			return nil, err
		}
		authMethods = append(authMethods, auth)

	case "password":
		authMethods = append(authMethods, ssh.Password(cm.config.Password))

	case "agent":
		auth, err := cm.createAgentAuth()
		if err != nil {
			return nil, err
		}
		authMethods = append(authMethods, auth)

	default:
		return nil, fmt.Errorf("unsupported auth method: %s", cm.config.AuthMethod)
	}

	return &ssh.ClientConfig{
		User:            cm.config.User,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // TODO: Implement proper host key verification
	}, nil
}

// createKeyAuth creates SSH key-based authentication
func (cm *ConnectionManager) createKeyAuth() (ssh.AuthMethod, error) {
	keyPath := cm.config.SSHKeyPath

	// Expand home directory
	if keyPath[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		keyPath = filepath.Join(home, keyPath[2:])
	}

	// Read private key file
	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key from %s: %w", keyPath, err)
	}

	// Parse private key
	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	cm.logger.Info("🔑 Using SSH key authentication", "key_path", keyPath)
	return ssh.PublicKeys(signer), nil
}

// createAgentAuth creates SSH agent-based authentication
func (cm *ConnectionManager) createAgentAuth() (ssh.AuthMethod, error) {
	// Connect to SSH agent
	agentSock := os.Getenv("SSH_AUTH_SOCK")
	if agentSock == "" {
		return nil, fmt.Errorf("SSH_AUTH_SOCK not set, SSH agent not available")
	}

	agentConn, err := net.Dial("unix", agentSock)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to SSH agent: %w", err)
	}

	agentClient := agent.NewClient(agentConn)
	cm.logger.Info("🤖 Using SSH agent authentication")

	return ssh.PublicKeysCallback(agentClient.Signers), nil
}

// GetClient returns the SSH client
func (cm *ConnectionManager) GetClient() *ssh.Client {
	return cm.client
}

// Close closes the SSH connection
func (cm *ConnectionManager) Close() error {
	if cm.client != nil {
		cm.logger.Info("🔌 Closing SSH connection")
		return cm.client.Close()
	}
	return nil
}

// IsConnected checks if the connection is active
func (cm *ConnectionManager) IsConnected() bool {
	return cm.client != nil
}

