# ShipIt - Self-Hosted Deployment Automation Platform

ShipIt is a self-hosted deployment automation platform that allows you to deploy backend and/or frontend applications on a server by providing only minimal configuration.

## Features

- 🚀 **Automated Deployment** - Deploy with a single command
- 📦 **Stack Detection** - Automatically detects Node.js, Java, Python, Go applications
- 🐳 **Docker Integration** - Generates Dockerfiles and docker-compose configurations
- 🗄️ **MySQL Provisioning** - Automatic database creation and user management
- 🌐 **NGINX Configuration** - Automatic reverse proxy setup with domain routing
- 🔧 **Minimal Configuration** - Just provide repo URLs and domain

## Prerequisites

The deployment server must have:

- Docker
- Docker Compose
- MySQL (running as system service)
- NGINX
- Git
- Go 1.22+ (for building ShipIt)

## Installation

### 1. Install Go (if not already installed)

```bash
sudo snap install go --classic
```

### 2. Clone and Build ShipIt

```bash
git clone <repository-url>
cd ShipIt
make deps
make build
sudo make install
```

### 3. Set MySQL Root Password

```bash
export MYSQL_ROOT_PASSWORD="your_mysql_root_password"
# Add to ~/.bashrc or ~/.zshrc for persistence
echo 'export MYSQL_ROOT_PASSWORD="your_mysql_root_password"' >> ~/.bashrc
```

### 4. Create ShipIt Workspace

```bash
sudo mkdir -p /opt/shipit/logs
sudo chown -R $USER:$USER /opt/shipit
```

## Usage

### 1. Create a deployment configuration file

```yaml
project_name: demo-app
domain: demo.dev.xyz

frontend:
  repo: git@github.com:org/frontend.git
  port: 3000

backend:
  repo: git@github.com:org/backend.git
  port: 8080

database:
  enabled: true
  db_name: demo_db
  db_user: demo_user
  db_password: password123
```

### 2. Configure DNS

Point your domain to the server IP using Route53 or your DNS provider:

```
demo.dev.xyz → 13.124.234.12
```

### 3. Deploy

```bash
shipit deploy deployment.yaml
```

## Configuration Examples

See the `examples/` directory for more configuration examples:

- `fullstack.yaml` - Full-stack application with frontend, backend, and database
- `frontend-only.yaml` - Frontend-only deployment
- `backend-only.yaml` - Backend with database

## Supported Stacks

- **Node.js** - Detected via `package.json`
- **Java Maven** - Detected via `pom.xml`
- **Java Gradle** - Detected via `build.gradle`
- **Python** - Detected via `requirements.txt`
- **Go** - Detected via `go.mod`
- **Custom** - Use existing `Dockerfile`

## Project Structure

```
/opt/shipit/
  ├── demo-app/
  │   ├── frontend/
  │   ├── backend/
  │   ├── docker-compose.yml
  │   └── .env
  └── logs/
      └── demo-app.log
```

## Development

### Build

```bash
make build
```

### Run Tests

```bash
make test
```

### Clean

```bash
make clean
```

## License

MIT

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

