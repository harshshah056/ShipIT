# 🔐 Private Repository Setup Guide

## How ShipIt Handles Private Repositories

ShipIt uses the system's `git` command, which means it uses **your existing Git authentication**. This is actually a feature - it respects your SSH keys, credentials, and Git config!

---

## ✅ Method 1: SSH Keys (Recommended for Bitbucket/GitHub)

### Step 1: Check if you have SSH keys
```bash
ls -la ~/.ssh/id_rsa
```

### Step 2: If no keys exist, create them
```bash
ssh-keygen -t rsa -b 4096 -C "your_email@example.com"
# Press Enter to accept defaults
# Optionally set a passphrase
```

### Step 3: Add your public key to Bitbucket/GitHub

**For Bitbucket:**
```bash
# Copy your public key
cat ~/.ssh/id_rsa.pub

# Then:
# 1. Go to Bitbucket → Personal Settings → SSH Keys
# 2. Click "Add Key"
# 3. Paste your public key
```

**For GitHub:**
```bash
# Copy your public key
cat ~/.ssh/id_rsa.pub

# Then:
# 1. Go to GitHub → Settings → SSH and GPG keys
# 2. Click "New SSH key"
# 3. Paste your public key
```

### Step 4: Add hosts to known_hosts
```bash
# For Bitbucket
ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts

# For GitHub
ssh-keyscan github.com >> ~/.ssh/known_hosts

# For GitLab
ssh-keyscan gitlab.com >> ~/.ssh/known_hosts
```

### Step 5: Test SSH connection
```bash
# Test Bitbucket
ssh -T git@bitbucket.org

# Test GitHub
ssh -T git@github.com

# You should see a success message
```

### Step 6: Use SSH URLs in Web UI
```
✅ git@bitbucket.org:yourorg/yourrepo.git
✅ git@github.com:yourorg/yourrepo.git
❌ https://bitbucket.org/yourorg/yourrepo.git (won't work without credentials)
```

---

## ✅ Method 2: HTTPS with Credentials (Alternative)

### Option A: Git Credential Helper (Recommended)
```bash
# Store credentials permanently
git config --global credential.helper store

# Clone any private repo once (will prompt for password)
git clone https://bitbucket.org/yourorg/yourrepo.git /tmp/test

# Credentials are now saved!
# ShipIt will use them automatically
```

### Option B: Personal Access Token

**For Bitbucket:**
1. Go to Bitbucket → Personal Settings → App passwords
2. Create an app password with `repository:read` permission
3. Use URL format:
   ```
   https://username:app_password@bitbucket.org/yourorg/yourrepo.git
   ```

**For GitHub:**
1. Go to GitHub → Settings → Developer settings → Personal access tokens
2. Generate new token with `repo` scope
3. Use URL format:
   ```
   https://username:token@github.com/yourorg/yourrepo.git
   ```

⚠️ **Security Note**: Tokens in URLs are visible in logs. SSH is more secure!

---

## 🧪 Testing Your Setup

### Test 1: Quick SSH Test
```bash
# Try cloning manually
git clone git@bitbucket.org:yourorg/yourrepo.git /tmp/test-clone

# If this works, ShipIt will work too!
```

### Test 2: Test via ShipIt Web UI
1. Open http://localhost:8888
2. Enter your private repo SSH URL
3. Click "🚀 Run Real Test"
4. Should clone successfully!

### Test 3: Check the logs
```bash
# Watch the server logs
# You'll see the git clone command output
```

---

## 🔧 Current Implementation

ShipIt currently uses:
```go
// internal/repo/manager.go
result := utils.ExecCommand("git", "clone", repoURL, destination)
```

This means:
- ✅ Uses your `~/.ssh/` keys automatically
- ✅ Uses your `~/.gitconfig` settings
- ✅ Uses your Git credential helper
- ✅ Respects `~/.ssh/config` settings
- ✅ Works exactly like manual `git clone`

---

## 🚀 Advanced: SSH Config

For multiple SSH keys or custom settings:

```bash
# Edit ~/.ssh/config
nano ~/.ssh/config
```

Add:
```
Host bitbucket.org
    HostName bitbucket.org
    User git
    IdentityFile ~/.ssh/id_rsa_bitbucket
    IdentitiesOnly yes

Host github.com
    HostName github.com
    User git
    IdentityFile ~/.ssh/id_rsa_github
    IdentitiesOnly yes
```

---

## 🐛 Troubleshooting

### Error: "Permission denied (publickey)"

**Solution 1**: Check SSH key is added to agent
```bash
eval "$(ssh-agent -s)"
ssh-add ~/.ssh/id_rsa
```

**Solution 2**: Verify key is on Bitbucket/GitHub
```bash
cat ~/.ssh/id_rsa.pub
# Copy and add to Bitbucket/GitHub
```

**Solution 3**: Test SSH connection
```bash
ssh -vT git@bitbucket.org
# Look for authentication errors
```

### Error: "Host key verification failed"

**Solution**: Add to known_hosts
```bash
ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts
```

### Error: "Authentication failed" (HTTPS)

**Solution**: Use SSH instead, or set up credential helper
```bash
git config --global credential.helper store
```

### Error: "Repository not found"

**Possible causes**:
1. Wrong URL
2. No access to repository
3. Repository is private but using HTTPS without credentials

**Solution**: 
- Verify URL is correct
- Check you have access to the repo
- Use SSH URL instead

---

## 📋 Quick Setup Checklist

For **Bitbucket SSH** (most common):

```bash
# 1. Generate SSH key (if needed)
[ ! -f ~/.ssh/id_rsa ] && ssh-keygen -t rsa -b 4096 -C "your_email@example.com"

# 2. Copy public key
cat ~/.ssh/id_rsa.pub
# → Add to Bitbucket → Personal Settings → SSH Keys

# 3. Add to known_hosts
ssh-keyscan bitbucket.org >> ~/.ssh/known_hosts

# 4. Test connection
ssh -T git@bitbucket.org

# 5. Use in ShipIt Web UI
# URL: git@bitbucket.org:yourorg/yourrepo.git
```

---

## 🎯 Recommended Approach

**For Production/Team Use:**
1. ✅ Use SSH keys (most secure)
2. ✅ Add SSH key to Bitbucket/GitHub
3. ✅ Use `git@...` URLs in ShipIt
4. ✅ Test manually first: `git clone git@bitbucket.org:...`

**For Quick Testing:**
1. Use a public repository first
2. Then set up SSH for private repos
3. Or use HTTPS with credential helper

---

## 🔒 Security Best Practices

1. **Never commit credentials** to Git
2. **Use SSH keys** instead of passwords
3. **Protect your private key**: `chmod 600 ~/.ssh/id_rsa`
4. **Use different keys** for different services (optional)
5. **Rotate keys periodically**
6. **Use passphrase** on SSH keys (optional but recommended)

---

## ✅ Verification

After setup, verify:
```bash
# 1. SSH key exists
ls -la ~/.ssh/id_rsa

# 2. Public key is readable
cat ~/.ssh/id_rsa.pub

# 3. Can connect to Bitbucket
ssh -T git@bitbucket.org

# 4. Can clone a private repo
git clone git@bitbucket.org:yourorg/yourrepo.git /tmp/verify

# 5. ShipIt can clone
# Use Web UI with: git@bitbucket.org:yourorg/yourrepo.git
```

---

## 🎉 Summary

**ShipIt works with private repos out of the box** if you have:
- ✅ SSH keys set up
- ✅ Keys added to Bitbucket/GitHub
- ✅ Host in known_hosts

**No special configuration needed in ShipIt!**

It uses your existing Git setup, just like running `git clone` manually.

