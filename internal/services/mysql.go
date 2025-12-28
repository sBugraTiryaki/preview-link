package services

import (
	"database/sql"
	"fmt"
	"os/exec"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/preview-link/preview-link/internal/config"
	"github.com/preview-link/preview-link/internal/logger"
)

type MySQLService struct {
	cfg *config.Config
	log *logger.Logger
}

func NewMySQLService(cfg *config.Config, log *logger.Logger) *MySQLService {
	return &MySQLService{cfg: cfg, log: log}
}

func (m *MySQLService) Start() error {
	m.log.Progress("Starting MySQL")

	// Start MySQL service
	cmd := exec.Command("mysqld", "--user=mysql", "--datadir=/var/lib/mysql")
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start MySQL: %w", err)
	}

	// Wait for MySQL to be ready
	if err := m.waitForReady(); err != nil {
		return err
	}

	// Create database and user
	if err := m.setupDatabase(); err != nil {
		return err
	}

	m.log.Success("MySQL started")
	return nil
}

func (m *MySQLService) waitForReady() error {
	m.log.Progress("Waiting for MySQL to be ready")

	for i := 0; i < 30; i++ {
		cmd := exec.Command("mysqladmin", "ping", "-h", "localhost", "--silent")
		if err := cmd.Run(); err == nil {
			return nil
		}
		time.Sleep(1 * time.Second)
	}

	return fmt.Errorf("MySQL failed to start within 30 seconds")
}

func (m *MySQLService) setupDatabase() error {
	m.log.Progress("Setting up database")

	db, err := sql.Open("mysql", "root@tcp(127.0.0.1:3306)/")
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	defer db.Close()

	// Create database
	_, err = db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", m.cfg.DBDatabase))
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	// Create user and grant privileges
	_, err = db.Exec(fmt.Sprintf(
		"CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s'",
		m.cfg.DBUsername, m.cfg.DBPassword,
	))
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	_, err = db.Exec(fmt.Sprintf(
		"GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost'",
		m.cfg.DBDatabase, m.cfg.DBUsername,
	))
	if err != nil {
		return fmt.Errorf("failed to grant privileges: %w", err)
	}

	_, err = db.Exec("FLUSH PRIVILEGES")
	if err != nil {
		return fmt.Errorf("failed to flush privileges: %w", err)
	}

	m.log.Success(fmt.Sprintf("Database '%s' created", m.cfg.DBDatabase))
	return nil
}

func (m *MySQLService) Stop() error {
	m.log.Progress("Stopping MySQL")
	cmd := exec.Command("mysqladmin", "shutdown", "-u", "root")
	return cmd.Run()
}
