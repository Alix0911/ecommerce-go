package apiclient

import "shop/internal/models"

// Login se connecte et garde le token pour les requêtes suivantes.
func (c *Client) Login(email, password string) (*models.User, error) {
	body := map[string]string{"email": email, "password": password}

	// La forme de la réponse de POST /api/login : {"token": "...", "user": {...}}
	var resp struct {
		Token string      `json:"token"`
		User  models.User `json:"user"`
	}
	if err := c.do("POST", "/api/login", body, &resp); err != nil {
		return nil, err
	}

	c.token = resp.Token
	return &resp.User, nil
}

// Logout supprime la session côté serveur puis oublie le token.
func (c *Client) Logout() error {
	err := c.do("POST", "/api/logout", nil, nil)
	c.token = ""
	return err
}

// Me renvoie l'utilisateur connecté.
func (c *Client) Me() (*models.User, error) {
	var u models.User
	if err := c.do("GET", "/api/me", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}
