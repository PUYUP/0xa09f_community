package config

import (
	"strings"
	"testing"
)

func TestProductionRefusesDevValues(t *testing.T) {
	t.Setenv("API_DEBUG", "false")
	t.Setenv("DJANGO_DEBUG", "false")
	t.Setenv("S3_ACCESS_KEY", "prod-key")
	t.Setenv("S3_SECRET_KEY", "prod-secret")

	t.Setenv("DATABASE_URL", "postgres://a09f_api:a09f_api@db:5432/a09f")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "development password") {
		t.Errorf("dev database password accepted: %v", err)
	}

	t.Setenv("DATABASE_URL", "postgres://a09f_api:Str0ng-Secret@db:5432/a09f")
	t.Setenv("S3_ACCESS_KEY", "a09f-dev-access")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "development keys") {
		t.Errorf("dev S3 key accepted: %v", err)
	}

	t.Setenv("S3_ACCESS_KEY", "prod-key")
	if _, err := Load(); err != nil {
		t.Errorf("production values refused: %v", err)
	}

	t.Setenv("API_DEBUG", "true") // development: the defaults are fine
	t.Setenv("DATABASE_URL", "postgres://a09f_api:a09f_api@db:5432/a09f")
	if _, err := Load(); err != nil {
		t.Errorf("dev values refused in debug mode: %v", err)
	}
}
