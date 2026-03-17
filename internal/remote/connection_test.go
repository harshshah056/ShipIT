package remote

import (
	"testing"

	"github.com/harsh/shipit/internal/config"
)

func TestNewConnectionManager(t *testing.T) {
	cfg := &config.RemoteConfig{
		Enabled:    true,
		Host:       "localhost",
		Port:       22,
		User:       "testuser",
		AuthMethod: "ssh_key",
		SSHKeyPath: "~/.ssh/id_rsa",
	}

	cm := NewConnectionManager(cfg)

	if cm == nil {
		t.Fatal("Expected connection manager, got nil")
	}

	if cm.config.Host != "localhost" {
		t.Errorf("Expected host 'localhost', got '%s'", cm.config.Host)
	}

	if cm.config.User != "testuser" {
		t.Errorf("Expected user 'testuser', got '%s'", cm.config.User)
	}
}

func TestCreateSSHConfig_InvalidAuthMethod(t *testing.T) {
	cfg := &config.RemoteConfig{
		Enabled:    true,
		Host:       "localhost",
		Port:       22,
		User:       "testuser",
		AuthMethod: "invalid_method",
	}

	cm := NewConnectionManager(cfg)
	_, err := cm.createSSHConfig()

	if err == nil {
		t.Error("Expected error for invalid auth method, got nil")
	}
}

func TestCreateSSHConfig_Password(t *testing.T) {
	cfg := &config.RemoteConfig{
		Enabled:    true,
		Host:       "localhost",
		Port:       22,
		User:       "testuser",
		AuthMethod: "password",
		Password:   "testpass",
	}

	cm := NewConnectionManager(cfg)
	sshConfig, err := cm.createSSHConfig()

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if sshConfig.User != "testuser" {
		t.Errorf("Expected user 'testuser', got '%s'", sshConfig.User)
	}

	if len(sshConfig.Auth) == 0 {
		t.Error("Expected auth methods, got none")
	}
}

func TestIsConnected(t *testing.T) {
	cfg := &config.RemoteConfig{
		Enabled:    true,
		Host:       "localhost",
		Port:       22,
		User:       "testuser",
		AuthMethod: "password",
		Password:   "testpass",
	}

	cm := NewConnectionManager(cfg)

	if cm.IsConnected() {
		t.Error("Expected not connected, but IsConnected returned true")
	}
}

