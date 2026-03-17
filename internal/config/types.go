package config

// DeploymentConfig represents the deployment configuration
type DeploymentConfig struct {
	ProjectName string           `yaml:"project_name"`
	Domain      string           `yaml:"domain"`
	Frontend    *ServiceConfig   `yaml:"frontend,omitempty"`
	Backend     *ServiceConfig   `yaml:"backend,omitempty"`
	Database    *DatabaseConfig  `yaml:"database,omitempty"`
	Remote      *RemoteConfig    `yaml:"remote,omitempty"`
}

// ServiceConfig represents frontend or backend service configuration
type ServiceConfig struct {
	Repo         string            `yaml:"repo"`
	Port         int               `yaml:"port"`
	BuildArgs    map[string]string `yaml:"build_args,omitempty"`
	BuildCommand string            `yaml:"build_command,omitempty"`
	EnvFile      string            `yaml:"env_file,omitempty"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Enabled    bool   `yaml:"enabled"`
	DBName     string `yaml:"db_name"`
	DBUser     string `yaml:"db_user"`
	DBPassword string `yaml:"db_password"`
}

// SystemConfig represents ShipIt system configuration
type SystemConfig struct {
	MySQL     MySQLConfig     `yaml:"mysql"`
	Workspace WorkspaceConfig `yaml:"workspace"`
	Nginx     NginxConfig     `yaml:"nginx"`
	Docker    DockerConfig    `yaml:"docker"`
}

// MySQLConfig represents MySQL configuration
type MySQLConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	RootUser     string `yaml:"root_user"`
	RootPassword string `yaml:"root_password"`
}

// WorkspaceConfig represents workspace configuration
type WorkspaceConfig struct {
	BasePath string `yaml:"base_path"`
	LogsPath string `yaml:"logs_path"`
}

// NginxConfig represents NGINX configuration
type NginxConfig struct {
	SitesAvailable string `yaml:"sites_available"`
	SitesEnabled   string `yaml:"sites_enabled"`
	ReloadCommand  string `yaml:"reload_command"`
	TestCommand    string `yaml:"test_command"`
}

// DockerConfig represents Docker configuration
type DockerConfig struct {
	NetworkMode string `yaml:"network_mode"`
}

// RemoteConfig represents remote deployment configuration
type RemoteConfig struct {
	Enabled     bool   `yaml:"enabled"`
	Host        string `yaml:"host"`
	Port        int    `yaml:"port"`
	User        string `yaml:"user"`
	AuthMethod  string `yaml:"auth_method"`  // "ssh_key", "password", "agent"
	SSHKeyPath  string `yaml:"ssh_key_path,omitempty"`
	Password    string `yaml:"password,omitempty"`
	DockerHost  string `yaml:"docker_host,omitempty"`
	Workspace   string `yaml:"workspace,omitempty"`
}
