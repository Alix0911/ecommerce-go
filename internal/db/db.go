package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(dsn string) (*sql.DB, error) {
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	database.SetMaxOpenConns(10)

	// Postgres peut mettre quelques secondes à démarrer dans Docker
	for attempt := 1; ; attempt++ {
		err = database.Ping()
		if err == nil {
			break
		}
		if attempt == 10 {
			return nil, fmt.Errorf("connexion à postgres: %w", err)
		}
		time.Sleep(time.Second)
	}

	if _, err := database.Exec(schema); err != nil {
		return nil, fmt.Errorf("migration: %w", err)
	}
	return database, nil
}
