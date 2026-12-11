// Package config reads API settings from the environment.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"a09f/api/internal/storage"
)

type Config struct {
	Addr             string
	DatabaseURL      string
	JWTPublicKeyFile string
	JWTIssuer        string
	JWTAudience      string
	Debug            bool
	// Public URL of the web app, used in links inside emails.
	FrontendURL string
	SMTP        SMTP
	S3          storage.Config
	// Create the bucket at start-up when missing (development only).
	S3CreateBucket bool
}

// SMTP reuses the auth service's variable names so both send through the
// same server (Mailpit in development).
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func Load() (Config, error) {
	port, err := strconv.Atoi(get("EMAIL_PORT", "1025"))
	if err != nil {
		return Config{}, fmt.Errorf("EMAIL_PORT: %w", err)
	}
	c := Config{
		Addr:             get("API_ADDR", ":8080"),
		DatabaseURL:      get("DATABASE_URL", ""),
		JWTPublicKeyFile: get("JWT_PUBLIC_KEY_FILE", "secrets/jwt_public.pem"),
		JWTIssuer:        get("JWT_ISSUER", "a09f-auth"),
		JWTAudience:      get("JWT_AUDIENCE", "a09f-api"),
		Debug:            isTrue(get("API_DEBUG", get("DJANGO_DEBUG", "false"))),
		FrontendURL:      strings.TrimRight(get("FRONTEND_URL", "http://localhost:5173"), "/"),
		S3: storage.Config{
			Endpoint:       get("S3_ENDPOINT", "http://localhost:8333"),
			PublicEndpoint: get("S3_PUBLIC_ENDPOINT", ""),
			PublicURL:      get("S3_PUBLIC_URL", ""),
			Region:         get("S3_REGION", "auto"),
			Bucket:         get("S3_BUCKET", "a09f-media"),
			AccessKey:      get("S3_ACCESS_KEY", ""),
			SecretKey:      get("S3_SECRET_KEY", ""),
		},
		S3CreateBucket: isTrue(get("S3_CREATE_BUCKET", "false")),
		SMTP: SMTP{
			Host:     get("EMAIL_HOST", "localhost"),
			Port:     port,
			Username: get("EMAIL_HOST_USER", ""),
			Password: get("EMAIL_HOST_PASSWORD", ""),
			From:     get("DEFAULT_FROM_EMAIL", "a09f <no-reply@a09f.local>"),
		},
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	if !c.Debug {
		if err := refuseDevValues(c); err != nil {
			return c, err
		}
	}
	return c, nil
}

// refuseDevValues stops a production API (API_DEBUG off) from starting with
// the development defaults from .env.example and deploy/compose.yml, which
// are public in the repository.
func refuseDevValues(c Config) error {
	if u, err := url.Parse(c.DatabaseURL); err == nil && u.User != nil {
		if pw, _ := u.User.Password(); pw == "" || pw == "a09f_api" {
			return fmt.Errorf("DATABASE_URL uses the development password; set a strong one for production")
		}
	}
	for _, dev := range []string{"a09f-dev-access", "a09f-dev-secret-change-me"} {
		if c.S3.AccessKey == dev || c.S3.SecretKey == dev {
			return fmt.Errorf("S3_ACCESS_KEY/S3_SECRET_KEY are the development keys; set the production ones")
		}
	}
	return nil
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
