# 🌐 ShipIt Web UI - Live Testing Guide

## 🎉 What's New?

The web interface now performs **REAL operations**:
- ✅ **Actually clones** your Git repositories
- ✅ **Actually detects** stack types from your code
- ✅ **Actually generates** production-ready Dockerfiles
- ✅ **Shows you** the generated Dockerfile content in the browser

## 🚀 Quick Start

### 1. Start the Web Server

```bash
make web
```

Or manually:
```bash
go build -o webserver cmd/webserver/main.go
./webserver
```

The server will start at: **http://localhost:8888**

### 2. Open in Browser

The browser should open automatically, or navigate to:
```
http://localhost:8888
```

## 📝 How to Use

### Step 1: Fill in Project Details

- **Project Name**: e.g., `my-app` (required)
- **Domain**: e.g., `myapp.example.com` (required)

### Step 2: Configure Services

#### Frontend Service
- Toggle ON if you have a frontend
- **Repository URL**: Your actual Git URL
  - Examples:
    - `git@bitbucket.org:yourorg/frontend.git`
    - `https://github.com/yourorg/frontend.git`
- **Port**: Default 3000
- **Stack Type**: 
  - `Auto-detect` (recommended) - will scan your repo
  - Or manually select: Node.js, Custom

#### Backend Service
- Toggle ON if you have a backend
- **Repository URL**: Your actual Git URL
- **Port**: Default 8080
- **Stack Type**:
  - `Auto-detect` (recommended)
  - Or select: Java Maven, Java Gradle, Python, Go, Node.js, Custom

#### Database (Optional)
- Toggle ON if you need MySQL
- Fill in database name, user, password

### Step 3: Test Your Configuration

#### Option A: Generate YAML
Click **"📄 Generate YAML"** to see the configuration file that would be created.

#### Option B: Run Real Test
Click **"🚀 Run Real Test"** to:
1. Clone your actual repositories
2. Detect the stack types
3. Generate real Dockerfiles
4. Show you the results in the browser

## 📋 Example Configuration

### Full-Stack Node.js + Java Application

```
Project Name: ecommerce-app
Domain: shop.example.com

Frontend:
  ✅ Enabled
  Repo: git@bitbucket.org:mycompany/shop-frontend.git
  Port: 3000
  Stack: Auto-detect

Backend:
  ✅ Enabled
  Repo: git@bitbucket.org:mycompany/shop-backend.git
  Port: 8080
  Stack: Auto-detect

Database:
  ✅ Enabled
  Name: shop_db
  User: shop_user
  Password: secure_password_123
```

## 📁 Where Are Files Saved?

After running a test, all files are saved to:
```
/tmp/shipit-web/<project-name>/
```

For example:
```
/tmp/shipit-web/ecommerce-app/
├── frontend/
│   ├── Dockerfile          ← Generated!
│   └── (cloned repo files)
└── backend/
    ├── Dockerfile          ← Generated!
    └── (cloned repo files)
```

You can inspect these files:
```bash
# View frontend Dockerfile
cat /tmp/shipit-web/ecommerce-app/frontend/Dockerfile

# View backend Dockerfile
cat /tmp/shipit-web/ecommerce-app/backend/Dockerfile
```

## 🔍 What Happens During Testing?

### Phase 1-2: Configuration
- ✅ Validates your input
- ✅ Checks required fields

### Phase 3: Repository Management
- ✅ Clones your Git repository
- ✅ Uses SSH keys if configured
- ✅ Supports HTTPS with credentials

### Phase 4: Stack Detection
- ✅ Scans for `package.json` (Node.js)
- ✅ Scans for `pom.xml` (Java Maven)
- ✅ Scans for `build.gradle` (Java Gradle)
- ✅ Scans for `requirements.txt` (Python)
- ✅ Scans for `go.mod` (Go)
- ✅ Checks for existing `Dockerfile` (Custom)

### Phase 5: Dockerfile Generation
- ✅ Creates optimized, multi-stage Dockerfiles
- ✅ Uses best practices for each stack
- ✅ Configures correct ports
- ✅ Sets up proper build processes

## ⚠️ Important Notes

### SSH Keys
If using SSH URLs (e.g., `git@bitbucket.org:...`), make sure:
- Your SSH keys are set up: `~/.ssh/id_rsa`
- The host is in known_hosts: `ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts`

### HTTPS URLs
If using HTTPS URLs, you may need credentials for private repos.

### Permissions
The server needs permission to:
- Clone repositories
- Write to `/tmp/shipit-web/`

## 🐛 Troubleshooting

### "Clone failed: Permission denied"
- Check your SSH keys
- Try HTTPS URL instead
- Make sure the repository exists and you have access

### "Detection failed: unknown stack"
- The repository might not have standard manifest files
- Try selecting the stack type manually instead of auto-detect
- Or add a custom Dockerfile to your repository

### "Generation failed"
- Check the error message in the output
- Verify the detected stack type is correct
- Check server logs for details

## 🎯 Next Steps

After successful testing:
1. Review the generated Dockerfiles
2. Copy them to your repository if needed
3. Proceed to Phase 6: Docker Compose Generation
4. Eventually use the full `shipit deploy` command

## 🔗 API Endpoints

The web server exposes:
- `POST /api/deploy` - Run deployment test
- `GET /api/health` - Health check

You can also test via curl:
```bash
curl -X POST http://localhost:8888/api/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "projectName": "test",
    "domain": "test.com",
    "frontend": {
      "repo": "https://github.com/vercel/next.js.git",
      "port": 3000,
      "stack": "auto"
    }
  }'
```

## 📞 Support

If you encounter issues:
1. Check the browser console (F12)
2. Check the server terminal output
3. Verify your repository URLs
4. Test with a public repository first

