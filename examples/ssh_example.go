package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"golang.org/x/crypto/ssh"
)

// Example 1: Connect with SSH Key
func connectWithSSHKey(host, user, keyPath string) (*ssh.Client, error) {
	// Step 1: Read the private key file
	keyBytes, err := ioutil.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %v", err)
	}

	// Step 2: Parse the private key
	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %v", err)
	}

	// Step 3: Create SSH client configuration
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer), // Use the private key for authentication
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // WARNING: Insecure! Use proper verification in production
	}

	// Step 4: Connect to the remote server
	client, err := ssh.Dial("tcp", host+":22", config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %v", err)
	}

	fmt.Println("✅ Connected successfully with SSH key!")
	return client, nil
}

// Example 2: Connect with Password
func connectWithPassword(host, user, password string) (*ssh.Client, error) {
	// Create SSH client configuration with password
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password), // Use password for authentication
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// Connect to the remote server
	client, err := ssh.Dial("tcp", host+":22", config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %v", err)
	}

	fmt.Println("✅ Connected successfully with password!")
	return client, nil
}

// Example 3: Execute a command on remote server
func executeCommand(client *ssh.Client, command string) (string, error) {
	// Step 1: Create a new session
	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %v", err)
	}
	defer session.Close()

	// Step 2: Run the command and get output
	output, err := session.CombinedOutput(command)
	if err != nil {
		return "", fmt.Errorf("failed to run command: %v", err)
	}

	return string(output), nil
}

// Example 4: Execute command with live output streaming
func executeCommandWithStreaming(client *ssh.Client, command string) error {
	// Create a new session
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create session: %v", err)
	}
	defer session.Close()

	// Attach stdout and stderr to our process
	session.Stdout = os.Stdout
	session.Stderr = os.Stderr

	// Run the command
	fmt.Printf("🚀 Executing: %s\n", command)
	if err := session.Run(command); err != nil {
		return fmt.Errorf("command failed: %v", err)
	}

	return nil
}

// Main function demonstrating usage
func main() {
	// Example configuration
	host := "192.168.1.100"
	user := "deploy"
	keyPath := os.ExpandEnv("$HOME/.ssh/id_rsa")

	// Method 1: Connect with SSH Key
	fmt.Println("📡 Connecting to remote server...")
	client, err := connectWithSSHKey(host, user, keyPath)
	if err != nil {
		log.Fatalf("Connection failed: %v", err)
	}
	defer client.Close()

	// Execute a simple command
	fmt.Println("\n📋 Checking Docker version...")
	output, err := executeCommand(client, "docker --version")
	if err != nil {
		log.Fatalf("Command failed: %v", err)
	}
	fmt.Printf("Output: %s\n", output)

	// Execute command with streaming
	fmt.Println("\n📦 Listing Docker containers...")
	if err := executeCommandWithStreaming(client, "docker ps -a"); err != nil {
		log.Fatalf("Command failed: %v", err)
	}

	// Execute deployment command
	fmt.Println("\n🚀 Running docker-compose...")
	if err := executeCommandWithStreaming(client, "cd /opt/myapp && docker-compose up -d"); err != nil {
		log.Fatalf("Deployment failed: %v", err)
	}

	fmt.Println("\n✅ All operations completed successfully!")
}

/*
USAGE EXAMPLES:

1. Connect with SSH Key:
   client, _ := connectWithSSHKey("192.168.1.100", "deploy", "~/.ssh/id_rsa")

2. Connect with Password:
   client, _ := connectWithPassword("192.168.1.100", "deploy", "secret123")

3. Execute command:
   output, _ := executeCommand(client, "docker ps")
   fmt.Println(output)

4. Execute with live streaming:
   executeCommandWithStreaming(client, "docker-compose up")
*/

