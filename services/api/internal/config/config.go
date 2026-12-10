// Package config reads API settings from the environment.
package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Addr             string
	DatabaseURL      string
	JWTPublicKeyFile string
	JWTIssuer        string
	JWTAudience      string
	Debug            bool
}

func Load() (Config, error) {
	c := Config{
		Addr:             get("API_ADDR", ":8080"),
		DatabaseURL:      get("DATABASE_URL", ""),
		JWTPublicKeyFile: get("JWT_PUBLIC_KEY_FILE", "secrets/jwt_public.pem"),
		JWTIssuer:        get("JWT_ISSUER", "a09f-auth"),
		JWTAudience:      get("JWT_AUDIENCE", "a09f-api"),
		Debug:            isTrue(get("API_DEBUG", get("DJANGO_DEBUG", "false"))),
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}

func get(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func isTrue(v string) bool {
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
