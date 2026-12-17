package apiclient

import (
	"fmt"

	"shop/internal/models"
)

type UserInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (c *Client) ListUsers() ([]models.User, error) {
	var users []models.User
	if err := c.do("GET", "/api/admin/users", nil, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (c *Client) CreateUser(u UserInput) error {
	return c.do("POST", "/api/admin/users", u, nil)
}

func (c *Client) UpdateUser(id int64, u UserInput) error {
	return c.do("PUT", fmt.Sprintf("/api/admin/users/%d", id), u, nil)
}

func (c *Client) ConfirmUser(id int64) error {
	return c.do("POST", fmt.Sprintf("/api/admin/users/%d/confirm", id), nil, nil)
}

func (c *Client) DeleteUser(id int64) error {
	return c.do("DELETE", fmt.Sprintf("/api/admin/users/%d", id), nil, nil)
}