# 🔐 How ShipIt Handles Private Repositories

## ✅ TL;DR - It Just Works!

**ShipIt uses your system's Git configuration**, so if you can run `git clone` manually, ShipIt can too!

---

## 🎯 Quick Answer

### For SSH URLs (Recommended)
```
git@bitbucket.org:yourorg/yourrepo.git
```

**Requirements:**
1. SSH keys set up (`~/.ssh/id_rsa`)
2. Public key added to Bitbucket/GitHub
3. Host in known_hosts

**Setup (30 seconds):**
```bash
# Add host to known_hosts
ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts

# Test connection
ssh -T git@bitbucket.org

# Done! Use in ShipIt Web UI
```

### For HTTPS URLs
```
https://bitbucket.org/yourorg/yourrepo.git
```

**Requirements:**
- Git credential helper configured
- Or use personal access token in URL

---

## 🔍 How It Works

### Current Implementation
```go
// internal/repo/manager.go
result := utils.ExecCommand("git", "clone", repoURL, destination)
```

This means ShipIt:
- ✅ Uses your `~/.ssh/` keys automatically
- ✅ Uses your `~/.gitconfig` settings  
- ✅ Uses your Git credential helper
- ✅ Respects `~/.ssh/config`
- ✅ Works exactly like `git clone`

### Authentication Flow

```
User enters repo URL in Web UI
         ↓
Backend calls: git clone <url>
         ↓
Git checks authentication:
  • SSH URL? → Uses ~/.ssh/id_rsa
  • HTTPS URL? → Uses credential helper
         ↓
If authenticated: Clone succeeds ✅
If not: Error with helpful message ❌
```

---

## 📋 Setup Methods

### Method 1: SSH Keys (Best for Teams)

**Pros:**
- ✅ Most secure
- ✅ No passwords needed
- ✅ Works with all Git providers
- ✅ Industry standard

**Setup:**
```bash
# 1. Check if you have keys
ls ~/.ssh/id_rsa

# 2. If not, create them
ssh-keygen -t rsa -b 4096 -C "your_email@example.com"

# 3. Copy public key
cat ~/.ssh/id_rsa.pub

# 4. Add to Bitbucket/GitHub
# Bitbucket: Personal Settings → SSH Keys
# GitHub: Settings → SSH and GPG keys

# 5. Add host to known_hosts
ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts

# 6. Test
ssh -T git@bitbucket.org
```

### Method 2: HTTPS with Credential Helper

**Pros:**
- ✅ Works through firewalls
- ✅ No SSH setup needed

**Setup:**
```bash
# Enable credential storage
git config --global credential.helper store

# Clone any private repo once (will prompt for password)
git clone https://bitbucket.org/yourorg/yourrepo.git /tmp/test

# Credentials saved! ShipIt will use them
```

### Method 3: Personal Access Token

**Pros:**
- ✅ Fine-grained permissions
- ✅ Can be revoked easily

**Setup:**
```bash
# Bitbucket: Personal Settings → App passwords
# GitHub: Settings → Developer settings → Personal access tokens

# Use in URL:
https://username:token@bitbucket.org/yourorg/yourrepo.git
```

⚠️ **Note:** Tokens in URLs are visible in logs!

---

## 🧪 Testing

### Test 1: Manual Git Clone
```bash
# Try cloning manually first
git clone git@bitbucket.org:yourorg/yourrepo.git /tmp/test

# If this works, ShipIt will work!
```

### Test 2: ShipIt Web UI
1. Open http://localhost:8888
2. Enter: `git@bitbucket.org:yourorg/yourrepo.git`
3. Click "🚀 Run Real Test"
4. Should work! ✅

### Test 3: Check Generated Files
```bash
ls -la /tmp/shipit-web/<project-name>/frontend/
cat /tmp/shipit-web/<project-name>/frontend/Dockerfile
```

---

## 🆘 Error Messages & Solutions

### Error: "Permission denied (publickey)"

**Meaning:** SSH authentication failed

**Solutions:**
```bash
# 1. Check SSH key exists
ls ~/.ssh/id_rsa

# 2. Add to SSH agent
eval "$(ssh-agent -s)"
ssh-add ~/.ssh/id_rsa

# 3. Verify public key is on Bitbucket/GitHub
cat ~/.ssh/id_rsa.pub

# 4. Test connection
ssh -T git@bitbucket.org
```

### Error: "Host key verification failed"

**Meaning:** Host not in known_hosts

**Solution:**
```bash
ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts
```

### Error: "Repository not found"

**Possible causes:**
1. Wrong URL
2. No access to repository
3. Repository doesn't exist

**Solution:**
- Verify URL is correct
- Check you have access
- Try cloning manually: `git clone <url> /tmp/test`

### Error: "Authentication failed" (HTTPS)

**Meaning:** No credentials for HTTPS

**Solutions:**
```bash
# Option 1: Use SSH instead
git@bitbucket.org:yourorg/yourrepo.git

# Option 2: Set up credential helper
git config --global credential.helper store
git clone https://bitbucket.org/yourorg/yourrepo.git /tmp/test
```

---

## 🎯 Recommended Setup

**For Production:**
```bash
# 1. Generate SSH key
ssh-keygen -t rsa -b 4096 -C "shipit@yourcompany.com"

# 2. Add to Bitbucket/GitHub
cat ~/.ssh/id_rsa.pub
# → Copy and add to your Git provider

# 3. Add hosts
ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts
ssh-keyscan github.com >> ~/.ssh/known_hosts

# 4. Test
ssh -T git@bitbucket.org

# 5. Use SSH URLs in ShipIt
git@bitbucket.org:yourorg/yourrepo.git
```

---

## 🔒 Security Notes

1. **SSH keys are secure** - Private key never leaves your machine
2. **Credential helper** - Stores credentials encrypted (on most systems)
3. **Personal access tokens** - Can be scoped and revoked
4. **Never commit credentials** - ShipIt doesn't store any credentials

---

## 📊 What You Tested

Based on the logs, you successfully:
- ✅ Tested with Bitbucket private repo: `git@bitbucket.org:veefin/adp-frontend.git`
- ✅ Tested with GitHub public repo: `https://github.com/LondheShubham153/todo-test.git`
- ✅ Stack detection worked (found custom Dockerfile)
- ✅ Files saved to `/tmp/shipit-web/my-demo-app-v1/`

**Your SSH keys are already working!** 🎉

---

## 🎉 Summary

**Private repositories work out of the box** with ShipIt if:
- ✅ You have SSH keys set up
- ✅ Keys are added to Bitbucket/GitHub  
- ✅ Host is in known_hosts

**No special configuration needed in ShipIt!**

It uses your existing Git authentication, just like running `git clone` manually.

---

## 📚 More Information

- **Detailed Setup:** See `PRIVATE_REPO_SETUP.md`
- **Web UI Guide:** See `WEB_UI_GUIDE.md`
- **Quick Start:** See `QUICK_START.md`

