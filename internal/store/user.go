package store

import (
	"database/sql"
	"errors"
	"shop/internal/models"
	"strings"
)

var ErrEmailTaken = errors.New("email déjà utilisé")
var ErrNotFound = errors.New("introuvable")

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

func GetUserByEmail(db *sql.DB, email string) (*models.User, error) {
	var u models.User
	err := db.QueryRow(
		`SELECT id, email, password_hash, role, confirmed, created_at
		 FROM users WHERE email = ?`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.Confirmed, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func ConfirmUser(db *sql.DB, email, code string) (bool, error) {
	res, err := db.Exec(
		`UPDATE users SET confirmed = 1, confirm_code = NULL
		 WHERE email = ? AND confirm_code = ? AND confirmed = 0`,
		email, code,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func SetResetCode(db *sql.DB, email, code string) error {
	_, err := db.Exec(`UPDATE users SET reset_code = ? WHERE email = ?`, code, email)
	return err
}

func ResetPassword(db *sql.DB, email, code, newHash string) (bool, error) {
	res, err := db.Exec(
		`UPDATE users SET password_hash = ?, reset_code = NULL
		 WHERE email = ? AND reset_code = ?`,
		newHash, email, code,
	)
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return false, err
	}

	_, err = db.Exec(
		`DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE email = ?)`,
		email,
	)
	return err == nil, err
}

func CreateUserWithRole(db *sql.DB, email, passwordHash, role string, confirmed bool) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO users (email, password_hash, role, confirmed) VALUES (?, ?, ?, ?)`,
		email, passwordHash, role, confirmed,
	)
	if isUniqueViolation(err) {
		return 0, ErrEmailTaken
	}
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}