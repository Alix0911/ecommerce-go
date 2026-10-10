package store

import (
	"database/sql"
	"errors"
	"strings"
)

var ErrEmailTaken = errors.New("email déjà utilisé")

func CreateUser(db *sql.DB, email, passwordHash, confirmCode string) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO users (email, password_hash, confirm_code) VALUES (?, ?, ?)`,
		email, passwordHash, confirmCode,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, ErrEmailTaken
		}
		return 0, err
	}
	return res.LastInsertId()
}