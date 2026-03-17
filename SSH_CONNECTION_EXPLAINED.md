# SSH Connection - Detailed Explanation

## 🔐 **What is SSH?**

**SSH (Secure Shell)** is a cryptographic network protocol for secure communication between two computers.

### **How SSH Works:**
```
┌─────────────┐                    ┌─────────────┐
│   Client    │ ←──── Encrypted ──→│   Server    │
│  (ShipIt)   │       Channel       │  (Remote)   │
└─────────────┘                    └─────────────┘
```

1. **Client** initiates connection to **Server** on port 22
2. **Handshake**: Exchange encryption keys
3. **Authentication**: Verify identity (key or password)
4. **Secure Channel**: All data encrypted
5. **Execute Commands**: Run commands remotely
6. **Transfer Files**: Send/receive files securely

---

## 🔑 **SSH Authentication Methods**

### **Method 1: SSH Key-Based (Public/Private Key Pair)**

#### **How It Works:**
```
User's Machine                    Remote Server
┌──────────────┐                 ┌──────────────┐
│ Private Key  │                 │ Public Key   │
│ id_rsa       │                 │ authorized_  │
│ (SECRET!)    │                 │ keys         │
└──────────────┘                 └──────────────┘
       │                                │
       └────── Cryptographic ───────────┘
               Verification
```

**Steps:**
1. User generates key pair: `ssh-keygen -t rsa -b 4096`
   - **Private Key**: `~/.ssh/id_rsa` (stays on your machine, NEVER share!)
   - **Public Key**: `~/.ssh/id_rsa.pub` (copy to server)

2. Copy public key to server: `ssh-copy-id user@server`
   - Adds public key to `~/.ssh/authorized_keys` on server

3. When connecting:
   - Client says: "I want to connect as user X"
   - Server sends challenge encrypted with public key
   - Client decrypts with private key and sends response
   - Server verifies: "You have the private key, you're authenticated!"

**In Go Code:**
```go
// Read private key file
keyBytes, _ := os.ReadFile("/home/user/.ssh/id_rsa")

// Parse private key
signer, _ := ssh.ParsePrivateKey(keyBytes)

// Create SSH config with key authentication
config := &ssh.ClientConfig{
    User: "deploy",
    Auth: []ssh.AuthMethod{
        ssh.PublicKeys(signer),
    },
}

// Connect to server
client, _ := ssh.Dial("tcp", "192.168.1.100:22", config)
```

---

### **Method 2: Password-Based**

#### **How It Works:**
```
Client                           Server
  │                                │
  ├──── "I'm user 'deploy'" ──────→│
  │                                │
  ├──── "Password: secret123" ────→│
  │                                │
  │←──── "Password correct!" ──────┤
  │                                │
  └──── Connected! ────────────────┘
```

**In Go Code:**
```go
config := &ssh.ClientConfig{
    User: "deploy",
    Auth: []ssh.AuthMethod{
        ssh.Password("secret123"),
    },
}

client, _ := ssh.Dial("tcp", "192.168.1.100:22", config)
```

---

### **Method 3: SSH Agent**

#### **How It Works:**
```
SSH Agent (Background Process)
┌────────────────────────────┐
│ Manages all your SSH keys  │
│ - id_rsa                   │
│ - id_ed25519               │
│ - work_key                 │
└────────────────────────────┘
         │
         └──→ ShipIt asks agent to authenticate
              Agent handles key management
```

**In Go Code:**
```go
// Connect to SSH agent
agentConn, _ := net.Dial("unix", os.Getenv("SSH_AUTH_SOCK"))
agentClient := agent.NewClient(agentConn)

config := &ssh.ClientConfig{
    User: "deploy",
    Auth: []ssh.AuthMethod{
        ssh.PublicKeysCallback(agentClient.Signers),
    },
}

client, _ := ssh.Dial("tcp", "192.168.1.100:22", config)
```

---

## 🔧 **Complete SSH Connection Flow in ShipIt**

### **Step-by-Step Process:**

```
1. User provides config:
   ┌─────────────────────────┐
   │ remote:                 │
   │   host: 192.168.1.100   │
   │   user: deploy          │
   │   auth_method: ssh_key  │
   │   ssh_key_path: ~/.ssh/id_rsa │
   └─────────────────────────┘

2. ShipIt reads private key:
   keyBytes := os.ReadFile("~/.ssh/id_rsa")

3. Parse the key:
   signer := ssh.ParsePrivateKey(keyBytes)

4. Create SSH client config:
   config := &ssh.ClientConfig{
       User: "deploy",
       Auth: []ssh.AuthMethod{ssh.PublicKeys(signer)},
       HostKeyCallback: ssh.InsecureIgnoreHostKey(), // or verify
   }

5. Dial (connect) to server:
   client := ssh.Dial("tcp", "192.168.1.100:22", config)

6. Now we have a connection! We can:
   - Execute commands
   - Transfer files
   - Create tunnels
```

---

## 📡 **What We Can Do After Connection**

### **1. Execute Commands**
```go
session, _ := client.NewSession()
output, _ := session.CombinedOutput("docker ps")
fmt.Println(string(output))
```

### **2. Transfer Files (SFTP)**
```go
sftpClient, _ := sftp.NewClient(client)
file, _ := sftpClient.Create("/remote/path/docker-compose.yml")
file.Write([]byte("version: '3'..."))
```

### **3. Stream Command Output**
```go
session, _ := client.NewSession()
stdout, _ := session.StdoutPipe()
session.Start("docker-compose up")

scanner := bufio.NewScanner(stdout)
for scanner.Scan() {
    fmt.Println(scanner.Text()) // Live logs!
}
```

---

## 🛡️ **Security Considerations**

### **Host Key Verification**
When you first SSH to a server, you see:
```
The authenticity of host '192.168.1.100' can't be established.
RSA key fingerprint is SHA256:xxxxx.
Are you sure you want to continue connecting (yes/no)?
```

**In Go, we handle this:**
```go
// Option 1: Accept any host (INSECURE - for testing only)
HostKeyCallback: ssh.InsecureIgnoreHostKey()

// Option 2: Verify against known_hosts file (SECURE)
HostKeyCallback: ssh.FixedHostKey(hostKey)

// Option 3: Trust on first use (TOFU)
HostKeyCallback: customHostKeyCallback()
```

---

## 📦 **Required Go Package**

```bash
go get golang.org/x/crypto/ssh
go get github.com/pkg/sftp
```

---

*Next: I'll show you the actual implementation code for ShipIt*

