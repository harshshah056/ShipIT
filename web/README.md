# ShipIt Web Interface

Interactive web UI for testing ShipIt deployment automation (Phases 1-5).

## Features

### ✅ Phase 1-2: Configuration
- Visual form for project configuration
- Real-time validation
- YAML generation

### ✅ Phase 3: Repository Management
- Configure frontend and backend repositories
- Support for Bitbucket, GitHub, GitLab

### ✅ Phase 4: Stack Detection
- Auto-detect or manually select stack types
- Supports: Node.js, Java (Maven/Gradle), Python, Go, Custom

### ✅ Phase 5: Dockerfile Generation
- Simulates Dockerfile generation for each stack
- Shows deployment progress

## Usage

### Start the Web Server

```bash
make web
```

Or manually:

```bash
go build -o webserver cmd/webserver/main.go
./webserver
```

The server will start at: **http://localhost:8888**

### Using the Interface

1. **Fill in Project Details**
   - Project name (required)
   - Domain (required)

2. **Configure Services**
   - Toggle frontend/backend/database as needed
   - Enter repository URLs
   - Set ports
   - Choose stack types (or use auto-detect)

3. **Generate YAML**
   - Click "📄 Generate YAML" to see the configuration file
   - Copy and save as `deployment.yaml`

4. **Test Deployment**
   - Click "🚀 Test Deployment" to simulate the deployment process
   - Watch the progress through Phases 1-5
   - See summary of what would be deployed

## Example Configuration

### Full-Stack Application

- **Project Name**: `my-app`
- **Domain**: `myapp.example.com`
- **Frontend**: 
  - Repo: `git@bitbucket.org:org/frontend.git`
  - Port: `3000`
  - Stack: Node.js (auto-detect)
- **Backend**:
  - Repo: `git@bitbucket.org:org/backend.git`
  - Port: `8080`
  - Stack: Java Maven (auto-detect)
- **Database**:
  - Enabled: Yes
  - Name: `myapp_db`
  - User: `myapp_user`
  - Password: `secure_password`

## What Gets Simulated

The web interface simulates the following phases:

1. **Configuration Parsing** - Validates your input
2. **Repository Cloning** - Shows which repos would be cloned
3. **Stack Detection** - Identifies application types
4. **Dockerfile Generation** - Creates optimized Dockerfiles

## Notes

- This is a **simulation** for testing Phases 1-5
- No actual repositories are cloned
- No actual Dockerfiles are created
- Use this to validate your configuration before actual deployment
- The generated YAML can be used with the actual `shipit deploy` command

## Technology Stack

- **Frontend**: Pure HTML, CSS, JavaScript (no frameworks)
- **Backend**: Go HTTP server
- **Styling**: Custom CSS with gradient design
- **Animations**: Smooth transitions and progress indicators

## Port Configuration

Default port: `8888`

To use a different port:

```bash
PORT=3000 ./webserver
```

## Browser Compatibility

Works with all modern browsers:
- Chrome/Edge (recommended)
- Firefox
- Safari
- Opera

