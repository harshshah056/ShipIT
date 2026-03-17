# ShipIt – MVP Architecture & Development Guardrails

## 1. Project Overview

**ShipIt** is a self-hosted deployment automation platform that allows a user to deploy backend and/or frontend applications on a server by providing only minimal configuration.

The system automates:

* Repository cloning
* Stack detection
* Dockerfile generation
* Container deployment
* MySQL database provisioning
* NGINX reverse proxy configuration
* Domain routing

The goal of the MVP is:

> Provide repo URLs + domain → fully deployed application on EC2 automatically.

The deployment server already contains:

* Docker
* Docker Compose
* MySQL (running as system service)
* NGINX
* Git

DNS mapping will be done manually using Route53 before deployment.

Example:

```
demo.dev.xyz → 13.124.234.12
```

ShipIt only configures the server.

---

# 2. MVP Scope

The MVP will support the following capabilities.

### Supported Features

* Backend deployment
* Frontend deployment
* Backend-only deployment
* Frontend-only deployment
* MySQL database creation
* Docker container deployment
* NGINX reverse proxy configuration
* Domain-based routing

### Not Included in MVP

These will be future improvements.

* Kubernetes
* Kafka provisioning
* SSL automation
* Multi-node deployment
* Git webhook auto deploy
* Deployment dashboard

---

# 3. Deployment Flow

This is the full runtime execution flow.

```
User
 │
 │ deployctl deploy deployment.yaml
 │
 ▼
ShipIt CLI
 │
 ▼
Config Parser
 │
 ▼
Deployment Engine
 │
 ├── Repo Manager
 │
 ├── Stack Detector
 │
 ├── Dockerfile Generator
 │
 ├── Docker Compose Generator
 │
 ├── MySQL Manager
 │
 ├── Container Deployment
 │
 ├── NGINX Config Generator
 │
 ▼
Application Live
```

---

# 4. Deployment Configuration File

The user provides a YAML file containing deployment configuration.

Example:

```yaml
project_name: demo-app

domain: demo.dev.xyz

frontend:
  repo: https://bitbucket.org/org/frontend
  port: 3000

backend:
  repo: https://bitbucket.org/org/backend
  port: 8080

database:
  enabled: true
  db_name: demo_db
  db_user: demo_user
  db_password: password123
```

### Rules

Frontend is optional.

Backend is optional.

Database is optional.

But at least one of frontend or backend must exist.

---

# 5. Server Directory Structure

ShipIt will maintain all projects inside a workspace.

```
/opt/shipit/

   demo-app/

       frontend/
       backend/

       docker-compose.yml
       .env
```

Logs:

```
/opt/shipit/logs/demo-app.log
```

---

# 6. NGINX Configuration Structure

ShipIt follows the existing NGINX structure.

```
/etc/nginx/sites-available/
/etc/nginx/sites-enabled/
```

Generated config example:

```
/etc/nginx/sites-available/demo.dev.xyz.conf
```

Example NGINX config:

```
server {

    listen 80;

    server_name demo.dev.xyz;

    location / {
        proxy_pass http://localhost:3000;
    }

    location /api {
        proxy_pass http://localhost:8080;
    }

}
```

Then ShipIt will run:

```
ln -s /etc/nginx/sites-available/demo.dev.xyz.conf \
      /etc/nginx/sites-enabled/demo.dev.xyz.conf

nginx -t
systemctl reload nginx
```

---

# 7. MySQL Database Provisioning

MySQL is installed as a system service.

ShipIt will create database and user.

Example SQL executed:

```
CREATE DATABASE demo_db;

CREATE USER 'demo_user'@'%' IDENTIFIED BY 'password123';

GRANT ALL PRIVILEGES ON demo_db.* TO 'demo_user'@'%';

FLUSH PRIVILEGES;
```

Guardrail:

If database exists → skip creation.

---

# 8. Repository Cloning

Repositories will be cloned inside workspace.

Example:

```
/opt/shipit/demo-app/frontend
/opt/shipit/demo-app/backend
```

Commands executed:

```
git clone <repo>
```

On redeploy:

```
git pull
```

---

# 9. Stack Detection

ShipIt automatically detects application stack.

Detection rules:

| File             | Stack        |
| ---------------- | ------------ |
| package.json     | Node / React |
| pom.xml          | Java Maven   |
| build.gradle     | Java Gradle  |
| requirements.txt | Python       |
| go.mod           | Go           |
| Dockerfile       | Custom       |

If Dockerfile exists → use that directly.

---

# 10. Dockerfile Generation

If repository has no Dockerfile, ShipIt generates one.

Example Node template:

```
FROM node:20

WORKDIR /app
COPY . .

RUN npm install
RUN npm run build

EXPOSE 3000

CMD ["npm","start"]
```

Example Java template:

```
FROM maven:3.9-eclipse-temurin-21 AS build

WORKDIR /app
COPY . .

RUN mvn clean package -DskipTests

FROM eclipse-temurin:21

COPY --from=build /app/target/*.jar app.jar

ENTRYPOINT ["java","-jar","app.jar"]
```

---

# 11. Docker Compose Generation

ShipIt dynamically generates docker-compose.yml.

Example:

```
version: "3"

services:

  backend:
    build: ./backend
    container_name: demo_backend
    ports:
      - "8080:8080"

  frontend:
    build: ./frontend
    container_name: demo_frontend
    ports:
      - "3000:3000"
```

Container naming rule:

```
project_service
```

Example:

```
demo_backend
demo_frontend
```

This prevents conflicts.

---

# 12. Container Deployment

Containers are started using:

```
docker compose up -d --build
```

Deployment steps:

```
Generate Dockerfiles
Generate docker-compose.yml
Build containers
Start containers
```

---

# 13. Guardrails

These guardrails must be implemented.

### Domain Validation

Check if domain config already exists.

```
/etc/nginx/sites-available/demo.dev.xyz.conf
```

If exists → abort deployment.

---

### Repository Validation

Validate repo accessibility.

```
git ls-remote <repo>
```

---

### Port Conflict Prevention

Ensure frontend and backend ports do not conflict.

---

### Database Safety

Before creating database:

```
SHOW DATABASES LIKE 'demo_db';
```

If exists → skip creation.

---

### Workspace Isolation

Each project runs in separate workspace.

```
/opt/shipit/project-name
```

---

### Container Naming Isolation

Containers must always follow:

```
projectname_servicename
```

Example:

```
demo_backend
demo_frontend
```

---

# 14. Code Architecture

Repository structure:

```
shipit/

cmd/
   shipit/

internal/

   config/
   repo/
   stack/
   docker/
   compose/
   mysql/
   nginx/
   deploy/
   utils/

templates/

examples/
```

---

# 15. Deployment Execution Order

Deployment engine must follow this exact order.

```
1 Parse deployment.yaml
2 Validate configuration
3 Create workspace
4 Clone repositories
5 Detect stack
6 Generate Dockerfiles
7 Generate docker-compose.yml
8 Create MySQL database
9 Build containers
10 Start containers
11 Generate NGINX config
12 Create symlink
13 Reload NGINX
```

---

# 16. CLI Usage

Command:

```
shipit deploy deployment.yaml
```

Example output:

```
Validating configuration
Cloning repositories
Detecting stack types
Generating Dockerfiles
Creating MySQL database
Building containers
Starting containers
Generating NGINX config
Reloading NGINX

Deployment successful

Application URL:
http://demo.dev.xyz
```

---

# 17. Expected Result

Frontend:

```
http://demo.dev.xyz
```

Backend API:

```
http://demo.dev.xyz/api
```

---

# 18. Future Enhancements

After MVP is stable.

Planned improvements:

* Automatic SSL via Certbot
* Deployment dashboard
* Git webhook auto deploy
* Multi-server orchestration
* Container scaling
* Redis/Kafka provisioning
* Deployment rollback

---

# 19. MVP Success Criteria

ShipIt MVP is successful if:

* User provides deployment.yaml
* CLI runs successfully
* Repositories are cloned
* Database is created
* Containers are running
* NGINX routes traffic correctly
* Application accessible via domain

Example final test:

```
shipit deploy deployment.yaml
```

Expected result:

```
Application live at:
http://demo.dev.xyz
```

---

End of ShipIt MVP Architecture Document
