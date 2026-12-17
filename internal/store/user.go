package store

import (
	"database/sql"
	"errors"

	"shop/internal/models"
)

var ErrEmailTaken = errors.New("email déjà utilisé")
var ErrNotFound = errors.New("introuvable")

func CreateUser(db *sql.DB, email, passwordHash, confirmCode string) (int64, error) {
	var id int64
	err := db.QueryRow(
		`INSERT INTO users (email, password_hash, confirm_code) VALUES ($1, $2, $3)
		 RETURNING id`,
		email, passwordHash, confirmCode,
	).Scan(&id)
	if isUniqueViolation(err) {
		return 0, ErrEmailTaken
	}
	return id, err
}

func GetUserByEmail(db *sql.DB, email string) (*models.User, error) {
	var u models.User
	err := db.QueryRow(
		`SELECT id, email, password_hash, role, confirmed, created_at
		 FROM users WHERE email = $1`, email,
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
		`UPDATE users SET confirmed = TRUE, confirm_code = NULL
		 WHERE email = $1 AND confirm_code = $2 AND confirmed = FALSE`,
		email, code,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func SetResetCode(db *sql.DB, email, code string) error {
	_, err := db.Exec(`UPDATE users SET reset_code = $1 WHERE email = $2`, code, email)
	return err
}

func ResetPassword(db *sql.DB, email, code, newHash string) (bool, error) {
	res, err := db.Exec(
		`UPDATE users SET password_hash = $1, reset_code = NULL
		 WHERE email = $2 AND reset_code = $3`,
		newHash, email, code,
	)
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return false, err
	}

	_, err = db.Exec(
		`DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE email = $1)`,
		email,
	)
	return err == nil, err
}

func CreateUserWithRole(db *sql.DB, email, passwordHash, role string, confirmed bool) (int64, error) {
	var id int64
	err := db.QueryRow(
		`INSERT INTO users (email, password_hash, role, confirmed) VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		email, passwordHash, role, confirmed,
	).Scan(&id)
	if isUniqueViolation(err) {
		return 0, ErrEmailTaken
	}
	return id, err
}

func ListUsers(db *sql.DB) ([]models.User, error) {
	rows, err := db.Query(`SELECT id, email, role, confirmed, created_at FROM users ORDER BY email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Role, &u.Confirmed, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func UpdateUser(db *sql.DB, id int64, email, role, newHash string) (bool, error) {
	res, err := db.Exec(
		`UPDATE users
		 SET email = $2, role = $3, password_hash = COALESCE(NULLIF($4, ''), password_hash)
		 WHERE id = $1`,
		id, email, role, newHash,
	)
	if isUniqueViolation(err) {
		return false, ErrEmailTaken
	}
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return false, err
	}

	if newHash != "" {
		if _, err := db.Exec(`DELETE FROM sessions WHERE user_id = $1`, id); err != nil {
			return false, err
		}
	}
	return true, nil
}

func ConfirmUserByID(db *sql.DB, id int64) (bool, error) {
	res, err := db.Exec(`UPDATE users SET confirmed = TRUE, confirm_code = NULL WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func DeleteUser(db *sql.DB, id int64) (bool, error) {
	res, err := db.Exec(
		`DELETE FROM users
		 WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM orders WHERE user_id = $1)`,
		id,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}