package models

import (
	"database/sql"
	"errors"
	"time"

	"github.com/siro-cc/gin-boilerplate/config"
	dbpkg "github.com/siro-cc/gin-boilerplate/db"
	"github.com/jmoiron/sqlx"
)

func unixTimestamp(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}

	return t.UTC().Unix()
}

func insertAndReturnID(conn *sqlx.DB, query string, args ...any) (int64, error) {
	if conn == nil {
		return 0, errors.New("database is not initialized")
	}

	if dbpkg.DriverName() == config.DatabaseDriverPostgres {
		var id int64
		if err := conn.QueryRowx(conn.Rebind(query+" RETURNING id"), args...).Scan(&id); err != nil {
			return 0, err
		}
		return id, nil
	}

	result, err := conn.Exec(conn.Rebind(query), args...)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func rowsAffected(result sql.Result) (int64, error) {
	if result == nil {
		return 0, nil
	}

	return result.RowsAffected()
}
