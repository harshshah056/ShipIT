# 🚀 ShipIt - Quick Start Guide

## 🌐 Web UI Testing (Recommended)

### Start the Web Interface
```bash
make web
```

### Open Browser
Navigate to: **http://localhost:8888**

### Test Your App
1. Enter project name and domain
2. Add your Git repository URL(s)
3. Click **"🚀 Run Real Test"**
4. See your generated Dockerfile in the browser!

### Example
```
Project: my-app
Domain: myapp.com
Frontend Repo: git@bitbucket.org:yourorg/frontend.git
Port: 3000
```

**Result**: Real Dockerfile generated at `/tmp/shipit-web/my-app/frontend/Dockerfile`

---

## 🖥️ CLI Testing (Alternative)

### Run Demo
```bash
make demo
```

Shows simulated deployment with all stack types.

### Test Real Repository
```bash
make test-real
./test-real examples/fullstack.yaml
```

---

## 📁 Project Status

### ✅ Completed Phases
- **Phase 1**: Foundation & CLI setup
- **Phase 2**: Configuration & validation
- **Phase 3**: Repository management (Git clone/pull)
- **Phase 4**: Stack detection (Node, Java, Python, Go)
- **Phase 5**: Dockerfile generation

### 🔄 Current Phase
- **Web UI**: Live testing interface ✅ COMPLETE

### ⏳ Next Phases
- **Phase 6**: Docker Compose generation
- **Phase 7**: MySQL database provisioning
- **Phase 8**: NGINX configuration
- **Phase 9**: Deployment orchestration
- **Phase 10**: CLI integration
- **Phase 11**: E2E testing
- **Phase 12**: Polish & release

---

## 🎯 Quick Commands

| Command | Description |
|---------|-------------|
| `make web` | Start web UI (http://localhost:8888) |
| `make demo` | Run CLI demo |
| `make test` | Run all tests |
| `make build` | Build the binary |
| `make test-real` | Build real repo test tool |

---

## 📚 Documentation

- **WEB_UI_GUIDE.md** - Detailed web UI guide
- **WEB_UI_COMPLETE.md** - Technical implementation details
- **DEVELOPMENT_ROADMAP.md** - Full project roadmap
- **PHASE1_COMPLETE.md** through **PHASE5_COMPLETE.md** - Phase summaries

---

## 🐛 Troubleshooting

### Web UI won't start
```bash
# Kill any existing process
pkill webserver
# Rebuild and restart
make web
```

### Repository clone fails
- Check SSH keys: `ls ~/.ssh/id_rsa`
- Add to known_hosts: `ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts`
- Or use HTTPS URL instead

### Can't see generated files
```bash
# Check the workspace
ls -la /tmp/shipit-web/<your-project-name>/
```

---

## 💡 Pro Tips

1. **Start with Web UI** - It's the easiest way to test
2. **Use Auto-detect** - Let ShipIt detect your stack type
3. **Test with public repos first** - Verify everything works
4. **Check the output** - Review generated Dockerfiles before using them
5. **Save your config** - Use "Generate YAML" to save your configuration

---

## 🎉 You're Ready!

Open **http://localhost:8888** and start testing your deployments!

