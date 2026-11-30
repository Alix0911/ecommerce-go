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

// Register crée un compte. Le serveur "envoie" un code de confirmation par email
// (dans ce projet : il est écrit dans les logs du serveur).
func (c *Client) Register(email, password string) error {
	body := map[string]string{"email": email, "password": password}
	return c.do("POST", "/api/register", body, nil)
}

// Confirm valide le compte avec le code reçu.
func (c *Client) Confirm(email, code string) error {
	body := map[string]string{"email": email, "code": code}
	return c.do("POST", "/api/confirm", body, nil)
}

// ForgotPassword demande un code de réinitialisation.
// L'API répond toujours OK, même si l'email n'existe pas (pour ne pas révéler
// quels emails ont un compte).
func (c *Client) ForgotPassword(email string) error {
	body := map[string]string{"email": email}
	return c.do("POST", "/api/password/forgot", body, nil)
}

// ResetPassword change le mot de passe avec le code reçu.
func (c *Client) ResetPassword(email, code, newPassword string) error {
	body := map[string]string{"email": email, "code": code, "new_password": newPassword}
	return c.do("POST", "/api/password/reset", body, nil)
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
