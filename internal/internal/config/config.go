package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"

	"github.com/spf13/pflag"
)

type Config struct {
	Server struct {
		Port int    `json:"port"`
		Host string `json:"host"`
	} `json:"server"`
	Auth struct {
		JWTSecret   string `json:"jwt_secret"`
		ExpireHours int    `json:"expire_hours"`
	} `json:"auth"`
	Database struct {
		Path string `json:"path"`
	} `json:"database"`
	Frontend struct {
		DistPath string `json:"dist_path"`
	} `json:"frontend"`
}

// generateJWTSecret generates a 32-character random hex string
func generateJWTSecret() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func Load() (*Config, error) {
	cfg := &Config{}

	// Set all defaults
	cfg.Server.Port = 8080
	cfg.Server.Host = "0.0.0.0"
	cfg.Auth.JWTSecret = generateJWTSecret()
	cfg.Auth.ExpireHours = 24
	cfg.Database.Path = "./data/admin.db"
	cfg.Frontend.DistPath = "./internal/embed/dist"

	// Parse CLI flags
	configFile := pflag.String("config", "config.json", "Path to config file")
	pflag.IntVar(&cfg.Server.Port, "port", cfg.Server.Port, "Server port")
	pflag.StringVar(&cfg.Server.Host, "host", cfg.Server.Host, "Server host")
	pflag.StringVar(&cfg.Auth.JWTSecret, "jwt-secret", cfg.Auth.JWTSecret, "JWT secret key")
	pflag.IntVar(&cfg.Auth.ExpireHours, "jwt-expire", cfg.Auth.ExpireHours, "JWT expiration in hours")
	pflag.StringVar(&cfg.Database.Path, "db-path", cfg.Database.Path, "Database path")
	pflag.Parse()

	// Load from JSON file if exists (preserves defaults for missing fields)
	if *configFile != "" {
		if data, err := os.ReadFile(*configFile); err == nil {
			json.Unmarshal(data, cfg) // Only overwrites fields present in JSON
		}
	}

	// Save config file if it doesn't exist (auto-generate on first run)
	if *configFile != "" {
		if _, err := os.Stat(*configFile); os.IsNotExist(err) {
			// Create data directory if it doesn't exist
			if cfg.Database.Path != "" && cfg.Database.Path[0] == '.' {
				dataDir := "./data"
				if err := os.MkdirAll(dataDir, 0755); err == nil {
					// Directory created successfully
				}
			}
			data, _ := json.MarshalIndent(cfg, "", "  ")
			os.WriteFile(*configFile, data, 0644)
		}
	}

	return cfg, nil
}
