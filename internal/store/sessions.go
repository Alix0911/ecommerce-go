package store

import (
	"database/sql"
	"time"
	"errors"
	"shop/internal/models"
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

func GetUserBySession(db *sql.DB, token string) (*models.User, error) {
	var u models.User
	err := db.QueryRow(
		`SELECT u.id, u.email, u.role, u.confirmed, u.created_at
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token = ? AND s.expires_at > CURRENT_TIMESTAMP`, token,
	).Scan(&u.ID, &u.Email, &u.Role, &u.Confirmed, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func DeleteSession(db *sql.DB, token string) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}
