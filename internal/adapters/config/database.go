package config

import (
	"fmt"
	"os"
)

type Database struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// NewDatabaseConfig reads DB_* environment variables. Host, user, password
// and name are required; port defaults to 5432 and sslmode to disable.
func NewDatabaseConfig() (Database, error) {
	c := Database{
		Host:     os.Getenv("DB_HOST"),
		Port:     envOr("DB_PORT", "5432"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
		SSLMode:  envOr("DB_SSLMODE", "disable"),
	}
	for name, value := range map[string]string{
		"DB_HOST": c.Host, "DB_USER": c.User, "DB_PASSWORD": c.Password, "DB_NAME": c.Name,
	} {
		if value == "" {
			return Database{}, fmt.Errorf("%s is required", name)
		}
	}
	return c, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
