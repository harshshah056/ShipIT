package utils

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// IsPortAvailable checks if a port is available on localhost
func IsPortAvailable(port int) bool {
	address := fmt.Sprintf("localhost:%d", port)
	conn, err := net.DialTimeout("tcp", address, 1*time.Second)
	if err != nil {
		// Port is available (connection failed)
		return true
	}
	// Port is in use (connection succeeded)
	conn.Close()
	return false
}

// GetProcessUsingPort returns the process name using the specified port
// Returns empty string if no process found or error occurs
func GetProcessUsingPort(port int) string {
	// Try lsof first (works on Linux and macOS)
	result := ExecCommand("lsof", "-i", fmt.Sprintf(":%d", port), "-t")
	if result.Error == nil && result.Stdout != "" {
		pid := strings.TrimSpace(result.Stdout)
		// Get process name from PID
		psResult := ExecCommand("ps", "-p", pid, "-o", "comm=")
		if psResult.Error == nil {
			return strings.TrimSpace(psResult.Stdout)
		}
	}

	// Try ss command (Linux)
	result = ExecCommand("ss", "-lptn", fmt.Sprintf("sport = :%d", port))
	if result.Error == nil && result.Stdout != "" {
		lines := strings.Split(result.Stdout, "\n")
		for _, line := range lines {
			if strings.Contains(line, fmt.Sprintf(":%d", port)) {
				// Extract process name from ss output
				parts := strings.Fields(line)
				for _, part := range parts {
					if strings.Contains(part, "users:") {
						return part
					}
				}
			}
		}
	}

	// Try netstat (fallback)
	result = ExecCommand("netstat", "-tulpn")
	if result.Error == nil && result.Stdout != "" {
		lines := strings.Split(result.Stdout, "\n")
		portStr := fmt.Sprintf(":%d", port)
		for _, line := range lines {
			if strings.Contains(line, portStr) {
				return "unknown process"
			}
		}
	}

	return ""
}

// CheckPortConflict checks if a port is available and returns an error with details if not
func CheckPortConflict(port int, serviceName string) error {
	if IsPortAvailable(port) {
		return nil
	}

	process := GetProcessUsingPort(port)
	if process != "" {
		return fmt.Errorf("port %d is already in use by %s (required for %s)", port, process, serviceName)
	}
	return fmt.Errorf("port %d is already in use (required for %s)", port, serviceName)
}

// FindAvailablePort finds an available port starting from the given port
func FindAvailablePort(startPort int) (int, error) {
	maxAttempts := 100
	for i := 0; i < maxAttempts; i++ {
		port := startPort + i
		if port > 65535 {
			break
		}
		if IsPortAvailable(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no available port found in range %d-%d", startPort, startPort+maxAttempts)
}

// SuggestAlternativePort suggests an alternative port if the requested one is in use
func SuggestAlternativePort(requestedPort int) (int, error) {
	if IsPortAvailable(requestedPort) {
		return requestedPort, nil
	}

	// Try common alternative ports
	alternatives := []int{
		requestedPort + 1,
		requestedPort + 10,
		requestedPort + 100,
	}

	for _, port := range alternatives {
		if port <= 65535 && IsPortAvailable(port) {
			return port, nil
		}
	}

	// Find any available port in a reasonable range
	return FindAvailablePort(requestedPort + 1)
}

// ValidatePortRange checks if a port is in a valid range
func ValidatePortRange(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port %d is out of valid range (1-65535)", port)
	}
	if port < 1024 {
		return fmt.Errorf("port %d is in privileged range (1-1023), consider using ports >= 1024", port)
	}
	return nil
}

// PortInfo contains information about a port
type PortInfo struct {
	Port      int
	Available bool
	Process   string
}

// GetPortInfo returns detailed information about a port
func GetPortInfo(port int) PortInfo {
	info := PortInfo{
		Port:      port,
		Available: IsPortAvailable(port),
	}
	if !info.Available {
		info.Process = GetProcessUsingPort(port)
	}
	return info
}

