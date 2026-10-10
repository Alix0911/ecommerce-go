package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", path)

	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	database.SetMaxOpenConns(1)

	if err := database.Ping(); err != nil {
		return nil, err
	}

	if _, err := database.Exec(schema); err != nil {
		return nil, fmt.Errorf("migration: %w", err)
	}
	return database, nil
}
