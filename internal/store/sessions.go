package store

import (
	"database/sql"
	"time"
)

const sqliteTime = "2006-01-02 15:04:05"

func CreateSession(db *sql.DB, userID int64, token string, ttl time.Duration) error {
	expires := time.Now().UTC().Add(ttl).Format(sqliteTime)
	_, err := db.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, expires,
	)
	return err
}
