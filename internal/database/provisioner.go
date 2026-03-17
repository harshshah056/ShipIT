package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
)

// Provisioner handles MySQL database provisioning
type Provisioner struct {
	logger *zap.SugaredLogger
	host   string
	port   int
	rootUser string
	rootPassword string
}

// Config holds database provisioning configuration
type Config struct {
	DBName     string
	DBUser     string
	DBPassword string
}

// NewProvisioner creates a new database provisioner
func NewProvisioner(logger *zap.SugaredLogger, host string, port int, rootUser, rootPassword string) *Provisioner {
	return &Provisioner{
		logger:       logger,
		host:         host,
		port:         port,
		rootUser:     rootUser,
		rootPassword: rootPassword,
	}
}

// Provision creates database and user if they don't exist
func (p *Provisioner) Provision(config *Config) error {
	p.logger.Info("Starting database provisioning", "database", config.DBName, "user", config.DBUser)

	// Connect to MySQL as root
	db, err := p.connect("")
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	defer db.Close()

	// Check if database exists
	dbExists, err := p.databaseExists(db, config.DBName)
	if err != nil {
		return fmt.Errorf("failed to check if database exists: %w", err)
	}

	if dbExists {
		p.logger.Info("Database already exists, skipping creation", "database", config.DBName)
	} else {
		// Create database
		if err := p.createDatabase(db, config.DBName); err != nil {
			return fmt.Errorf("failed to create database: %w", err)
		}
		p.logger.Info("Database created successfully", "database", config.DBName)
	}

	// Skip user creation and privilege granting if using root user
	if config.DBUser == "root" {
		p.logger.Info("Using root user, skipping user creation and privilege granting")
	} else {
		// Check if user exists
		userExists, err := p.userExists(db, config.DBUser)
		if err != nil {
			return fmt.Errorf("failed to check if user exists: %w", err)
		}

		if userExists {
			p.logger.Info("User already exists, skipping creation", "user", config.DBUser)
		} else {
			// Create user
			if err := p.createUser(db, config.DBUser, config.DBPassword); err != nil {
				return fmt.Errorf("failed to create user: %w", err)
			}
			p.logger.Info("User created successfully", "user", config.DBUser)
		}

		// Grant privileges (always run to ensure permissions are correct)
		if err := p.grantPrivileges(db, config.DBName, config.DBUser); err != nil {
			return fmt.Errorf("failed to grant privileges: %w", err)
		}
		p.logger.Info("Privileges granted successfully", "database", config.DBName, "user", config.DBUser)
	}

	// Validate connection with new credentials
	if err := p.validateConnection(config); err != nil {
		return fmt.Errorf("failed to validate connection: %w", err)
	}
	p.logger.Info("Database provisioning completed successfully", "database", config.DBName)

	return nil
}

// connect establishes a connection to MySQL
func (p *Provisioner) connect(dbName string) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", p.rootUser, p.rootPassword, p.host, p.port, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// databaseExists checks if a database exists
func (p *Provisioner) databaseExists(db *sql.DB, dbName string) (bool, error) {
	var count int
	query := "SELECT COUNT(*) FROM INFORMATION_SCHEMA.SCHEMATA WHERE SCHEMA_NAME = ?"
	err := db.QueryRow(query, dbName).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// userExists checks if a user exists
func (p *Provisioner) userExists(db *sql.DB, username string) (bool, error) {
	var count int
	query := "SELECT COUNT(*) FROM mysql.user WHERE User = ?"
	err := db.QueryRow(query, username).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// createDatabase creates a new database
func (p *Provisioner) createDatabase(db *sql.DB, dbName string) error {
	query := fmt.Sprintf("CREATE DATABASE `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName)
	_, err := db.Exec(query)
	return err
}

// createUser creates a new MySQL user
func (p *Provisioner) createUser(db *sql.DB, username, password string) error {
	query := fmt.Sprintf("CREATE USER '%s'@'%%' IDENTIFIED BY '%s'", username, password)
	_, err := db.Exec(query)
	return err
}

// grantPrivileges grants all privileges on a database to a user
func (p *Provisioner) grantPrivileges(db *sql.DB, dbName, username string) error {
	query := fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'%%'", dbName, username)
	if _, err := db.Exec(query); err != nil {
		return err
	}

	_, err := db.Exec("FLUSH PRIVILEGES")
	return err
}

// validateConnection validates that the new user can connect to the database
func (p *Provisioner) validateConnection(config *Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", config.DBUser, config.DBPassword, p.host, p.port, config.DBName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return err
	}

	// Try a simple query
	var result int
	if err := db.QueryRow("SELECT 1").Scan(&result); err != nil {
		return err
	}

	return nil
}

// TestConnection tests the MySQL root connection
func (p *Provisioner) TestConnection() error {
	db, err := p.connect("")
	if err != nil {
		return err
	}
	defer db.Close()
	return nil
}

// DropDatabase drops a database (use with caution!)
func (p *Provisioner) DropDatabase(dbName string) error {
	p.logger.Warn("Dropping database", "database", dbName)

	db, err := p.connect("")
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	defer db.Close()

	query := fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", dbName)
	_, err = db.Exec(query)
	return err
}

// DropUser drops a user (use with caution!)
func (p *Provisioner) DropUser(username string) error {
	p.logger.Warn("Dropping user", "user", username)

	db, err := p.connect("")
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	defer db.Close()

	query := fmt.Sprintf("DROP USER IF EXISTS '%s'@'%%'", username)
	_, err = db.Exec(query)
	if err != nil {
		return err
	}

	_, err = db.Exec("FLUSH PRIVILEGES")
	return err
}

// GetDatabaseInfo returns information about a database
func (p *Provisioner) GetDatabaseInfo(dbName string) (map[string]interface{}, error) {
	db, err := p.connect("")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	defer db.Close()

	info := make(map[string]interface{})

	// Check if database exists
	exists, err := p.databaseExists(db, dbName)
	if err != nil {
		return nil, err
	}
	info["exists"] = exists

	if !exists {
		return info, nil
	}

	// Get database size
	var sizeBytes sql.NullInt64
	query := `
		SELECT SUM(data_length + index_length)
		FROM information_schema.TABLES
		WHERE table_schema = ?
	`
	err = db.QueryRow(query, dbName).Scan(&sizeBytes)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	if sizeBytes.Valid {
		info["size_bytes"] = sizeBytes.Int64
		info["size_mb"] = float64(sizeBytes.Int64) / 1024 / 1024
	} else {
		info["size_bytes"] = 0
		info["size_mb"] = 0.0
	}

	// Get table count
	var tableCount int
	query = "SELECT COUNT(*) FROM information_schema.TABLES WHERE table_schema = ?"
	err = db.QueryRow(query, dbName).Scan(&tableCount)
	if err != nil {
		return nil, err
	}
	info["table_count"] = tableCount

	return info, nil
}

