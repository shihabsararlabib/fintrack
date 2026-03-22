package config

import "os"

// Config holds application configuration.
type Config struct {
	DBPath             string
	Addr               string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleCallbackURL  string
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
	if v := os.Getenv("GOOGLE_CLIENT_ID"); v != "" {
		c.GoogleClientID = v
	}
	if v := os.Getenv("GOOGLE_CLIENT_SECRET"); v != "" {
		c.GoogleClientSecret = v
	}
	c.GoogleCallbackURL = os.Getenv("GOOGLE_CALLBACK_URL")
	if c.GoogleCallbackURL == "" {
		c.GoogleCallbackURL = "http://localhost:8080/api/auth/google/callback"
	}
	return c
}
