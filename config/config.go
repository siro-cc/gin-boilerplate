package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	// DatabaseDriverPostgres identifies the PostgreSQL driver.
	DatabaseDriverPostgres = "postgres"
	// DatabaseDriverMySQL identifies the MySQL driver.
	DatabaseDriverMySQL = "mysql"
)

// Config groups all runtime configuration.
type Config struct {
	App    AppConfig
	Server ServerConfig
	Auth   AuthConfig
	DB     DatabaseConfig
	Redis  RedisConfig
	CORS   CORSConfig
}

// AppConfig holds app-level settings.
type AppConfig struct {
	Env     string
	Version string
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port            string
	SSLEnabled      bool
	TLSCertFile     string
	TLSKeyFile      string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

// DatabaseConfig holds SQL database settings.
type DatabaseConfig struct {
	Driver          string
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	DSNOverride     string
	AutoMigrate     bool
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// RedisConfig holds Redis settings.
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// CORSConfig holds cross-origin settings.
type CORSConfig struct {
	AllowedOrigins []string
}

func defaultDatabaseConfig(driver string) DatabaseConfig {
	cfg := DatabaseConfig{
		Driver:          DatabaseDriverPostgres,
		Host:            "localhost",
		Port:            "5432",
		User:            "postgres",
		Password:        "postgres",
		Name:            "golang_gin_db",
		DSNOverride:     "",
		AutoMigrate:     false,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 30 * time.Minute,
	}

	switch driver {
	case DatabaseDriverMySQL:
		cfg.Driver = DatabaseDriverMySQL
		cfg.Port = "3306"
		cfg.User = "root"
		cfg.Password = ""
	}

	return cfg
}

// Default returns the default scaffold configuration.
func Default() Config {
	return Config{
		App: AppConfig{
			Env:     "LOCAL",
			Version: "3.0",
		},
		Server: ServerConfig{
			Port:            "9000",
			SSLEnabled:      false,
			TLSCertFile:     "./cert/myCA.cer",
			TLSKeyFile:      "./cert/myCA.key",
			ReadTimeout:     15 * time.Second,
			WriteTimeout:    15 * time.Second,
			IdleTimeout:     60 * time.Second,
			ShutdownTimeout: 10 * time.Second,
		},
		Auth: AuthConfig{
			AccessSecret:  "change-me-access-secret",
			RefreshSecret: "change-me-refresh-secret",
			AccessTTL:     15 * time.Minute,
			RefreshTTL:    7 * 24 * time.Hour,
		},
		DB: defaultDatabaseConfig(DatabaseDriverPostgres),
		Redis: RedisConfig{
			Addr:     "127.0.0.1:6379",
			Password: "",
			DB:       1,
		},
		CORS: CORSConfig{
			AllowedOrigins: []string{"http://localhost"},
		},
	}
}

// Load reads optional .env values and returns validated configuration.
func Load() (Config, error) {
	_ = godotenv.Load(".env")

	cfg := Default()
	var err error

	if value, ok := lookupEnv("ENV"); ok {
		cfg.App.Env = value
	}
	if value, ok := lookupEnv("API_VERSION"); ok {
		cfg.App.Version = value
	}
	if cfg.Server.SSLEnabled, err = envBool("SSL", cfg.Server.SSLEnabled); err != nil {
		return Config{}, err
	}
	if value, ok := lookupEnv("PORT"); ok {
		cfg.Server.Port = value
	}
	if value, ok := lookupEnv("TLS_CERT_FILE"); ok {
		cfg.Server.TLSCertFile = value
	}
	if value, ok := lookupEnv("TLS_KEY_FILE"); ok {
		cfg.Server.TLSKeyFile = value
	}
	if cfg.Server.ReadTimeout, err = envDuration("SERVER_READ_TIMEOUT", cfg.Server.ReadTimeout); err != nil {
		return Config{}, err
	}
	if cfg.Server.WriteTimeout, err = envDuration("SERVER_WRITE_TIMEOUT", cfg.Server.WriteTimeout); err != nil {
		return Config{}, err
	}
	if cfg.Server.IdleTimeout, err = envDuration("SERVER_IDLE_TIMEOUT", cfg.Server.IdleTimeout); err != nil {
		return Config{}, err
	}
	if cfg.Server.ShutdownTimeout, err = envDuration("SERVER_SHUTDOWN_TIMEOUT", cfg.Server.ShutdownTimeout); err != nil {
		return Config{}, err
	}

	if value, ok := lookupEnv("ACCESS_SECRET"); ok {
		cfg.Auth.AccessSecret = value
	}
	if value, ok := lookupEnv("REFRESH_SECRET"); ok {
		cfg.Auth.RefreshSecret = value
	}
	if cfg.Auth.AccessTTL, err = envDuration("AUTH_ACCESS_TTL", cfg.Auth.AccessTTL); err != nil {
		return Config{}, err
	}
	if cfg.Auth.RefreshTTL, err = envDuration("AUTH_REFRESH_TTL", cfg.Auth.RefreshTTL); err != nil {
		return Config{}, err
	}

	if value, ok := lookupEnv("DB_DRIVER"); ok {
		cfg.DB.Driver = value
		defaults := defaultDatabaseConfig(cfg.DB.DriverName())
		cfg.DB.Host = defaults.Host
		cfg.DB.Port = defaults.Port
		cfg.DB.User = defaults.User
		cfg.DB.Password = defaults.Password
		cfg.DB.Name = defaults.Name
	}
	if value, ok := lookupEnv("DB_HOST"); ok {
		cfg.DB.Host = value
	}
	if value, ok := lookupEnv("DB_PORT"); ok {
		cfg.DB.Port = value
	}
	if value, ok := lookupEnv("DB_USER"); ok {
		cfg.DB.User = value
	}
	if value, ok := lookupEnv("DB_PASS"); ok {
		cfg.DB.Password = value
	}
	if value, ok := lookupEnv("DB_NAME"); ok {
		cfg.DB.Name = value
	}
	if value, ok := lookupEnv("DB_DSN"); ok {
		cfg.DB.DSNOverride = value
	}
	if cfg.DB.AutoMigrate, err = envBool("DB_AUTO_MIGRATE", cfg.DB.AutoMigrate); err != nil {
		return Config{}, err
	}
	if cfg.DB.MaxOpenConns, err = envInt("DB_MAX_OPEN_CONNS", cfg.DB.MaxOpenConns); err != nil {
		return Config{}, err
	}
	if cfg.DB.MaxIdleConns, err = envInt("DB_MAX_IDLE_CONNS", cfg.DB.MaxIdleConns); err != nil {
		return Config{}, err
	}
	if cfg.DB.ConnMaxLifetime, err = envDuration("DB_CONN_MAX_LIFETIME", cfg.DB.ConnMaxLifetime); err != nil {
		return Config{}, err
	}

	if value, ok := lookupEnv("REDIS_HOST"); ok {
		cfg.Redis.Addr = value
	}
	if value, ok := lookupEnv("REDIS_PASSWORD"); ok {
		cfg.Redis.Password = value
	}
	if cfg.Redis.DB, err = envInt("REDIS_DB", cfg.Redis.DB); err != nil {
		return Config{}, err
	}

	if value, ok := lookupEnv("CORS_ALLOWED_ORIGINS"); ok {
		cfg.CORS.AllowedOrigins = parseList(value)
	}

	return cfg, cfg.Validate()
}

// Validate checks for invalid combinations.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Server.Port) == "" {
		return errors.New("PORT must not be empty")
	}
	if strings.TrimSpace(c.Auth.AccessSecret) == "" || strings.TrimSpace(c.Auth.RefreshSecret) == "" {
		return errors.New("ACCESS_SECRET and REFRESH_SECRET must not be empty")
	}
	if c.Auth.AccessTTL <= 0 || c.Auth.RefreshTTL <= 0 {
		return errors.New("auth token TTLs must be positive")
	}
	switch c.DB.DriverName() {
	case DatabaseDriverPostgres, DatabaseDriverMySQL:
	default:
		return fmt.Errorf("DB_DRIVER must be one of %q or %q", DatabaseDriverPostgres, DatabaseDriverMySQL)
	}
	if strings.TrimSpace(c.DB.DSNOverride) == "" {
		if strings.TrimSpace(c.DB.Host) == "" || strings.TrimSpace(c.DB.Port) == "" || strings.TrimSpace(c.DB.Name) == "" {
			return errors.New("database host, port, and name must not be empty")
		}
	}
	if strings.TrimSpace(c.Redis.Addr) == "" {
		return errors.New("REDIS_HOST must not be empty")
	}
	if c.Server.SSLEnabled {
		if strings.TrimSpace(c.Server.TLSCertFile) == "" || strings.TrimSpace(c.Server.TLSKeyFile) == "" {
			return errors.New("TLS_CERT_FILE and TLS_KEY_FILE must be set when SSL is enabled")
		}
	}
	if c.DB.MaxOpenConns < 1 || c.DB.MaxIdleConns < 1 {
		return errors.New("database pool sizes must be positive")
	}
	if c.Server.ReadTimeout <= 0 || c.Server.WriteTimeout <= 0 || c.Server.IdleTimeout <= 0 || c.Server.ShutdownTimeout <= 0 {
		return errors.New("server timeouts must be positive")
	}
	if len(c.CORS.AllowedOrigins) == 0 {
		return errors.New("CORS_ALLOWED_ORIGINS must contain at least one origin")
	}

	return nil
}

// IsProduction reports whether the app runs in production mode.
func (c Config) IsProduction() bool {
	return strings.EqualFold(c.App.Env, "PRODUCTION")
}

// IsTest reports whether the app runs in test mode.
func (c Config) IsTest() bool {
	return strings.EqualFold(c.App.Env, "TEST")
}

// DriverName returns the normalized SQL driver name.
func (c DatabaseConfig) DriverName() string {
	driver := strings.ToLower(strings.TrimSpace(c.Driver))
	if driver == "" {
		return DatabaseDriverPostgres
	}

	return driver
}

// DSN builds the driver-specific connection string.
func (c DatabaseConfig) DSN(sslEnabled bool) string {
	if strings.TrimSpace(c.DSNOverride) != "" {
		return c.DSNOverride
	}

	switch c.DriverName() {
	case DatabaseDriverMySQL:
		return fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true&charset=utf8mb4&loc=%s",
			c.User,
			c.Password,
			c.Host,
			c.Port,
			c.Name,
			url.QueryEscape("UTC"),
		)
	default:
		return postgresDSN(c, sslEnabled)
	}
}

func postgresDSN(c DatabaseConfig, sslEnabled bool) string {
	sslMode := "disable"
	if sslEnabled {
		sslMode = "require"
	}

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host,
		c.Port,
		c.User,
		c.Password,
		c.Name,
		sslMode,
	)
}

func lookupEnv(key string) (string, bool) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return "", false
	}

	value = strings.TrimSpace(value)
	if value == "" {
		return "", false
	}

	return value, true
}

func envBool(key string, fallback bool) (bool, error) {
	raw, ok := lookupEnv(key)
	if !ok {
		return fallback, nil
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback, fmt.Errorf("invalid %s: %w", key, err)
	}

	return value, nil
}

func envInt(key string, fallback int) (int, error) {
	raw, ok := lookupEnv(key)
	if !ok {
		return fallback, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback, fmt.Errorf("invalid %s: %w", key, err)
	}

	return value, nil
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw, ok := lookupEnv(key)
	if !ok {
		return fallback, nil
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback, fmt.Errorf("invalid %s: %w", key, err)
	}

	return value, nil
}

func parseList(value string) []string {
	parts := strings.Split(value, ",")
	results := make([]string, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		results = append(results, part)
	}

	return results
}
