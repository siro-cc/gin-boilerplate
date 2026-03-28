package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadUsesDefaultsWhenEnvValuesAreEmpty(t *testing.T) {
	for _, key := range []string{
		"ENV",
		"API_VERSION",
		"PORT",
		"SSL",
		"TLS_CERT_FILE",
		"TLS_KEY_FILE",
		"ACCESS_SECRET",
		"REFRESH_SECRET",
		"AUTH_ACCESS_TTL",
		"AUTH_REFRESH_TTL",
		"DB_DRIVER",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASS",
		"DB_NAME",
		"DB_DSN",
		"DB_AUTO_MIGRATE",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME",
		"REDIS_HOST",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"CORS_ALLOWED_ORIGINS",
		"SERVER_READ_TIMEOUT",
		"SERVER_WRITE_TIMEOUT",
		"SERVER_IDLE_TIMEOUT",
		"SERVER_SHUTDOWN_TIMEOUT",
	} {
		t.Setenv(key, "")
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	defaults := Default()
	if cfg.App.Version != defaults.App.Version {
		t.Fatalf("expected default version %q, got %q", defaults.App.Version, cfg.App.Version)
	}
	if cfg.Server.Port != defaults.Server.Port {
		t.Fatalf("expected default port %q, got %q", defaults.Server.Port, cfg.Server.Port)
	}
	if len(cfg.CORS.AllowedOrigins) != 1 || cfg.CORS.AllowedOrigins[0] != defaults.CORS.AllowedOrigins[0] {
		t.Fatalf("expected default allowed origins %v, got %v", defaults.CORS.AllowedOrigins, cfg.CORS.AllowedOrigins)
	}
}

func TestLoadParsesConfiguredValues(t *testing.T) {
	for _, key := range []string{
		"ENV",
		"API_VERSION",
		"PORT",
		"SSL",
		"ACCESS_SECRET",
		"REFRESH_SECRET",
		"AUTH_ACCESS_TTL",
		"AUTH_REFRESH_TTL",
		"DB_DRIVER",
		"DB_DSN",
		"DB_AUTO_MIGRATE",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME",
		"REDIS_DB",
		"CORS_ALLOWED_ORIGINS",
		"SERVER_READ_TIMEOUT",
		"SERVER_WRITE_TIMEOUT",
		"SERVER_IDLE_TIMEOUT",
		"SERVER_SHUTDOWN_TIMEOUT",
	} {
		t.Setenv(key, "")
	}

	t.Setenv("ENV", "PRODUCTION")
	t.Setenv("API_VERSION", "9.9.9")
	t.Setenv("PORT", "8080")
	t.Setenv("SSL", "true")
	t.Setenv("ACCESS_SECRET", "access-secret")
	t.Setenv("REFRESH_SECRET", "refresh-secret")
	t.Setenv("AUTH_ACCESS_TTL", "20m")
	t.Setenv("AUTH_REFRESH_TTL", "240h")
	t.Setenv("DB_AUTO_MIGRATE", "true")
	t.Setenv("DB_MAX_OPEN_CONNS", "25")
	t.Setenv("DB_MAX_IDLE_CONNS", "12")
	t.Setenv("DB_CONN_MAX_LIFETIME", "45m")
	t.Setenv("REDIS_DB", "9")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://api.example.com, https://admin.example.com")
	t.Setenv("SERVER_READ_TIMEOUT", "20s")
	t.Setenv("SERVER_WRITE_TIMEOUT", "25s")
	t.Setenv("SERVER_IDLE_TIMEOUT", "90s")
	t.Setenv("SERVER_SHUTDOWN_TIMEOUT", "12s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if !cfg.IsProduction() {
		t.Fatal("expected production mode")
	}
	if cfg.App.Version != "9.9.9" {
		t.Fatalf("expected version 9.9.9, got %q", cfg.App.Version)
	}
	if cfg.Server.Port != "8080" {
		t.Fatalf("expected port 8080, got %q", cfg.Server.Port)
	}
	if !cfg.Server.SSLEnabled {
		t.Fatal("expected SSL to be enabled")
	}
	if cfg.Auth.AccessSecret != "access-secret" || cfg.Auth.RefreshSecret != "refresh-secret" {
		t.Fatalf("unexpected auth secrets: %+v", cfg.Auth)
	}
	if cfg.Auth.AccessTTL != 20*time.Minute || cfg.Auth.RefreshTTL != 240*time.Hour {
		t.Fatalf("unexpected auth ttl config: %+v", cfg.Auth)
	}
	if !cfg.DB.AutoMigrate {
		t.Fatal("expected DB auto migrate to be enabled")
	}
	if cfg.DB.MaxOpenConns != 25 || cfg.DB.MaxIdleConns != 12 {
		t.Fatalf("unexpected DB pool config: %+v", cfg.DB)
	}
	if cfg.DB.ConnMaxLifetime != 45*time.Minute {
		t.Fatalf("expected DB conn max lifetime 45m, got %s", cfg.DB.ConnMaxLifetime)
	}
	if cfg.Redis.DB != 9 {
		t.Fatalf("expected redis db 9, got %d", cfg.Redis.DB)
	}
	if len(cfg.CORS.AllowedOrigins) != 2 {
		t.Fatalf("expected 2 allowed origins, got %v", cfg.CORS.AllowedOrigins)
	}
	if cfg.Server.ReadTimeout != 20*time.Second || cfg.Server.WriteTimeout != 25*time.Second {
		t.Fatalf("unexpected server timeout config: %+v", cfg.Server)
	}
}

func TestLoadAppliesMySQLDriverDefaults(t *testing.T) {
	for _, key := range []string{
		"ENV",
		"API_VERSION",
		"PORT",
		"SSL",
		"ACCESS_SECRET",
		"REFRESH_SECRET",
		"AUTH_ACCESS_TTL",
		"AUTH_REFRESH_TTL",
		"DB_DRIVER",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASS",
		"DB_NAME",
		"DB_DSN",
		"DB_AUTO_MIGRATE",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME",
		"REDIS_HOST",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"CORS_ALLOWED_ORIGINS",
		"SERVER_READ_TIMEOUT",
		"SERVER_WRITE_TIMEOUT",
		"SERVER_IDLE_TIMEOUT",
		"SERVER_SHUTDOWN_TIMEOUT",
	} {
		t.Setenv(key, "")
	}

	t.Setenv("DB_DRIVER", DatabaseDriverMySQL)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.DB.DriverName() != DatabaseDriverMySQL {
		t.Fatalf("expected DB driver %q, got %q", DatabaseDriverMySQL, cfg.DB.DriverName())
	}
	if cfg.DB.Port != "3306" {
		t.Fatalf("expected MySQL default port 3306, got %q", cfg.DB.Port)
	}
	if cfg.DB.User != "root" {
		t.Fatalf("expected MySQL default user root, got %q", cfg.DB.User)
	}
	if !strings.Contains(cfg.DB.DSN(false), "parseTime=true") {
		t.Fatalf("expected MySQL DSN, got %q", cfg.DB.DSN(false))
	}
}
