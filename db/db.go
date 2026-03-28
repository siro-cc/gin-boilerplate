package db

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/siro-cc/gin-boilerplate/config"
	_redis "github.com/go-redis/redis/v7"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var dbConn *sqlx.DB
var driverName string

//go:embed migrations/*/*.sql
var migrationsFS embed.FS

type migration struct {
	version string
	sql     string
}

// Init connects to the configured SQL database.
func Init(cfg config.Config) error {
	var err error

	driverName = cfg.DB.DriverName()

	dbConn, err = sqlx.Connect(driverName, cfg.DB.DSN(cfg.Server.SSLEnabled))
	if err != nil {
		return err
	}

	dbConn.SetMaxOpenConns(cfg.DB.MaxOpenConns)
	dbConn.SetMaxIdleConns(cfg.DB.MaxIdleConns)
	dbConn.SetConnMaxLifetime(cfg.DB.ConnMaxLifetime)

	return dbConn.Ping()
}

// DriverName returns the configured SQL driver name.
func DriverName() string {
	return driverName
}

// GetDB returns the sqlx database connection.
func GetDB() *sqlx.DB {
	return dbConn
}

// RedisClient holds the Redis connection.
var RedisClient *_redis.Client

// InitRedis connects to Redis.
func InitRedis(cfg config.Config) error {
	RedisClient = _redis.NewClient(&_redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	if err := RedisClient.Ping().Err(); err != nil {
		_ = RedisClient.Close()
		RedisClient = nil
		return err
	}

	return nil
}

// GetRedis returns the Redis client.
func GetRedis() *_redis.Client {
	return RedisClient
}

// EnsureSchema applies pending SQL migrations to the current database.
func EnsureSchema() error {
	if dbConn == nil {
		return errors.New("database is not initialized")
	}

	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	if err := ensureMigrationTable(); err != nil {
		return err
	}

	return applyMigrations(migrations)
}

// Ping checks the SQL database connection.
func Ping(ctx context.Context) error {
	if dbConn == nil {
		return errors.New("database is not initialized")
	}

	return dbConn.PingContext(ctx)
}

// PingRedis checks the Redis connection.
func PingRedis(_ context.Context) error {
	if RedisClient == nil {
		return errors.New("redis is not initialized")
	}

	return RedisClient.Ping().Err()
}

// Close closes initialized dependencies.
func Close() error {
	var errs []string

	if RedisClient != nil {
		if err := RedisClient.Close(); err != nil {
			errs = append(errs, err.Error())
		}
		RedisClient = nil
	}

	if dbConn != nil {
		if err := dbConn.Close(); err != nil {
			errs = append(errs, err.Error())
		}
		dbConn = nil
	}

	driverName = ""

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}

	return nil
}

func loadMigrations() ([]migration, error) {
	if driverName == "" {
		return nil, errors.New("database driver is not initialized")
	}

	files, err := fs.Glob(migrationsFS, fmt.Sprintf("migrations/%s/*.sql", driverName))
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no migrations found for driver %q", driverName)
	}

	sort.Strings(files)

	migrations := make([]migration, 0, len(files))
	for _, file := range files {
		sqlBytes, err := migrationsFS.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", file, err)
		}

		migrations = append(migrations, migration{
			version: path.Base(file),
			sql:     string(sqlBytes),
		})
	}

	return migrations, nil
}

func ensureMigrationTable() error {
	_, err := dbConn.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	return nil
}

func applyMigrations(migrations []migration) error {
	for _, migration := range migrations {
		applied, err := migrationApplied(migration.version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		if !usesTransactionalMigrations() {
			if _, err := dbConn.Exec(migration.sql); err != nil {
				return fmt.Errorf("apply migration %s: %w", migration.version, err)
			}
			if _, err := dbConn.Exec(dbConn.Rebind(`INSERT INTO schema_migrations (version) VALUES (?)`), migration.version); err != nil {
				return fmt.Errorf("record migration %s: %w", migration.version, err)
			}
			continue
		}

		tx, err := dbConn.Beginx()
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", migration.version, err)
		}

		if _, err := tx.Exec(migration.sql); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %s: %w", migration.version, err)
		}

		if _, err := tx.Exec(dbConn.Rebind(`INSERT INTO schema_migrations (version) VALUES (?)`), migration.version); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", migration.version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", migration.version, err)
		}
	}

	return nil
}

func usesTransactionalMigrations() bool {
	return driverName != config.DatabaseDriverMySQL
}

func migrationApplied(version string) (bool, error) {
	var applied bool
	err := dbConn.Get(
		&applied,
		dbConn.Rebind(`SELECT EXISTS (
			SELECT 1
			FROM schema_migrations
			WHERE version = ?
		)`),
		version,
	)
	if err != nil {
		return false, fmt.Errorf("check migration %s: %w", version, err)
	}

	return applied, nil
}
