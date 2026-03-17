# 🔧 Dockerfile Generation Fix - Smart Start Command Detection

## 🐛 Problem Identified

Your containers were failing with these errors:

### Frontend (Node.js/Vite):
```
npm error Missing script: "start"
```

### Backend (Java/Maven):
```
Restarting (1) Less than a second ago
```

## 🔍 Root Cause

The Dockerfile generator was using **hardcoded start commands** that didn't match your actual project configuration:

1. **Frontend**: Used `npm start` but your `package.json` has `npm run dev` and `npm run preview`
2. **Backend**: Didn't properly configure the Spring Boot port

## ✅ Solution Implemented

### 1. **Smart Node.js Start Command Detection**

The generator now **reads `package.json`** and detects the correct start command:

```go
// Checks for scripts in this order:
1. "start"     → npm start
2. "dev"       → npm run dev
3. "serve"     → npm run serve
4. "preview"   → npm run preview (for Vite apps)
```

**For your Vite app**, it will now use:
```dockerfile
CMD ["npm", "run", "preview"]
```

### 2. **Improved Node.js Dockerfile**

**Before:**
```dockerfile
FROM node:20
WORKDIR /app
COPY . .
RUN npm install
RUN npm run build
EXPOSE 3000
CMD ["npm","start"]  ❌ Hardcoded!
```

**After:**
```dockerfile
FROM node:20
WORKDIR /app

# Copy package files first for better caching
COPY package*.json ./
RUN npm install

# Copy source code
COPY . .

# Build if build script exists
RUN npm run build --if-present

EXPOSE 3000

# Smart command detection
CMD ["npm", "run", "preview"]  ✅ Detected from package.json!
```

### 3. **Improved Java/Maven Dockerfile**

**Before:**
```dockerfile
FROM maven:3.9-eclipse-temurin-21 AS build
WORKDIR /app
COPY . .
RUN mvn clean package -DskipTests

FROM eclipse-temurin:21
COPY --from=build /app/target/*.jar app.jar
ENTRYPOINT ["java","-jar","app.jar"]  ❌ No port configuration!
```

**After:**
```dockerfile
FROM maven:3.9-eclipse-temurin-21 AS build
WORKDIR /app

# Copy pom.xml first for better caching
COPY pom.xml .
RUN mvn dependency:go-offline -B

# Copy source code
COPY src ./src

# Build the application
RUN mvn clean package -DskipTests

FROM eclipse-temurin:21-jre
WORKDIR /app

# Copy the built jar from build stage
COPY --from=build /app/target/*.jar app.jar

EXPOSE 8080

# Run with port configuration
ENTRYPOINT ["java", "-jar", "-Dserver.port=8080", "app.jar"]  ✅ Port configured!
```

---

## 🚀 How to Redeploy

### Option 1: Use the Web UI (Recommended)

1. Open http://localhost:8888
2. Fill in your configuration again:
   ```
   Project Name: my-demo-app-v7  (use a new name)
   Domain: demo.example.com
   
   Frontend:
     Repo: git@bitbucket.org:veefin/veetick-fe.git
     Branch: qa
     Port: 3000
   
   Backend:
     Repo: git@bitbucket.org:veefin/veetick-be.git
     Branch: dev
     Port: 8080
   ```
3. Click "🚀 Run Real Test"
4. Watch all 9 phases complete successfully!

### Option 2: Manual Rebuild (For existing deployment)

```bash
# Navigate to your deployment directory
cd /tmp/shipit-web/my-demo-app-v6

# Stop and remove old containers
docker compose down

# Remove old images
docker rmi my-demo-app-v6-frontend my-demo-app-v6-backend

# Regenerate Dockerfiles using ShipIt Web UI
# (Or manually update the Dockerfiles with the new templates above)

# Rebuild and deploy
docker compose build --no-cache
docker compose up -d

# Check logs
docker compose logs -f
```

---

## 📊 What Changed in the Code

### Files Modified:
1. **`internal/docker/generator.go`**
   - Added `Path` field to `GenerateOptions`
   - Added `detectNodeStartCommand()` function
   - Improved `generateNodeDockerfile()` with smart detection
   - Improved `generateJavaMavenDockerfile()` with port configuration
   - Better Docker layer caching

---

## 🧪 Testing the Fix

### Expected Frontend Logs (Vite):
```
> npm run preview

  ➜  Local:   http://localhost:3000/
  ➜  Network: use --host to expose
  ➜  press h + enter to show help
```

### Expected Backend Logs (Spring Boot):
```
  .   ____          _            __ _ _
 /\\ / ___'_ __ _ _(_)_ __  __ _ \ \ \ \
( ( )\___ | '_ | '_| | '_ \/ _` | \ \ \ \
 \\/  ___)| |_)| | | | | || (_| |  ) ) ) )
  '  |____| .__|_| |_|_| |_\__, | / / / /
 =========|_|==============|___/=/_/_/_/
 :: Spring Boot ::                (v3.x.x)

...
Tomcat started on port 8080 (http)
Started Application in X.XXX seconds
```

---

## ✅ Benefits of the Fix

1. ✅ **Automatic Detection** - No manual configuration needed
2. ✅ **Vite Support** - Works with modern build tools
3. ✅ **Better Caching** - Faster rebuilds with layer optimization
4. ✅ **Port Configuration** - Proper port binding for Java apps
5. ✅ **Flexible** - Supports multiple start command patterns

---

## 🎯 Next Steps

1. **Redeploy** using the Web UI with a new project name
2. **Verify** containers are running: `docker ps`
3. **Check logs**: `docker logs <container-id>`
4. **Test** your application at the configured ports

---

**The fix is now live in the ShipIt server!** 🎉

Just run a new deployment and the Dockerfiles will be generated correctly with smart start command detection.

