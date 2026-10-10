package models

type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
	Confirmed    bool   `json:"confirmed"`
	CreatedAt    string `json:"created_at"`
}
