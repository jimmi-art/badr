// Package config loads application configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

type API struct {
	Port string
}

// NewAPIConfig reads PORT (default 8080).
func NewAPIConfig() (API, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return API{}, fmt.Errorf("invalid PORT %q", port)
	}
	return API{Port: port}, nil
}
