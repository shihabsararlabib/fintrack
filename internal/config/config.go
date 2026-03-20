package config

import "os"

// Config holds application configuration.
type Config struct {
	DBPath string
	Addr   string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	c := Config{
		DBPath: "fintrack.db",
		Addr:   ":8080",
	}
	if v := os.Getenv("FINTRACK_DB"); v != "" {
		c.DBPath = v
	}
	if v := os.Getenv("FINTRACK_ADDR"); v != "" {
		c.Addr = v
	}
	return c
}
