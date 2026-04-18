package config

import (
	"gopkg.in/yaml.v3"
	"os"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	MQTT     MQTTConfig     `yaml:"mqtt"`
	InfluxDB InfluxDBConfig `yaml:"influxdb"`
	Database DatabaseConfig `yaml:"database"`
	Security SecurityConfig `yaml:"security"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port         string `yaml:"port"`
	Host         string `yaml:"host"`
	ReadTimeout  int    `yaml:"read_timeout"`  // seconds
	WriteTimeout int    `yaml:"write_timeout"` // seconds
	CORS         CORS   `yaml:"cors"`
}

type CORS struct {
	Enabled          bool     `yaml:"enabled"`
	AllowedOrigins   []string `yaml:"allowed_origins"`
	AllowedMethods   []string `yaml:"allowed_methods"`
	AllowedHeaders   []string `yaml:"allowed_headers"`
	ExposedHeaders   []string `yaml:"exposed_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
}

// MQTTConfig holds MQTT broker configuration
type MQTTConfig struct {
	BrokerURL      string `yaml:"broker_url"`
	ClientID       string `yaml:"client_id"`
	Username       string `yaml:"username"`
	Password       string `yaml:"password"`
	QoS            byte   `yaml:"qos"`
	Retained       bool   `yaml:"retained"`
	ConnectionRetries int  `yaml:"connection_retries"`
}

// InfluxDBConfig holds InfluxDB configuration
type InfluxDBConfig struct {
	URL       string `yaml:"url"`
	Token     string `yaml:"token"`
	Org       string `yaml:"org"`
	Bucket    string `yaml:"bucket"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
	Timeout   int    `yaml:"timeout"` // seconds
}

// DatabaseConfig holds SQLite configuration
type DatabaseConfig struct {
	Path string `yaml:"path"`
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	JWTSecret    string `yaml:"jwt_secret"`
	APIKeyLength int    `yaml:"api_key_length"`
	SessionTTL   int    `yaml:"session_ttl"` // minutes
	PasswordSalt string `yaml:"password_salt"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig() (*Config, error) {
	config := &Config{}
	
	// Default values
	config.Server.Port = "8080"
	config.Server.Host = "0.0.0.0"
	config.MQTT.BrokerURL = "tcp://localhost:1883"
	config.InfluxDB.URL = "http://localhost:8086"
	config.Database.Path = "./data/app.db"
	config.Security.APIKeyLength = 32
	config.Security.SessionTTL = 60 // 60 minutes

	// Try to load from file, but ignore if it doesn't exist
	data, err := os.ReadFile("config/app_config.yaml")
	if err != nil {
		// If config file doesn't exist, use defaults
		return config, nil
	}

	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}