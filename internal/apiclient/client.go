// Package apiclient permet aux CLI (client et admin) de parler à l'API HTTP.
// C'est le seul package du front qui fait des requêtes HTTP : les écrans
// Bubble Tea appellent ces fonctions et ne savent rien de HTTP ni du JSON.
package apiclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client garde l'adresse de l'API et le token de session.
type Client struct {
	baseURL string
	http    *http.Client
	token   string // rempli par Login, envoyé à chaque requête
}

// New crée un client pour l'API située à baseURL (ex. "http://localhost:8080").
func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		// Timeout : sans lui, un serveur qui ne répond pas bloquerait le CLI indéfiniment.
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

// LoggedIn indique si un token de session est présent.
func (c *Client) LoggedIn() bool {
	return c.token != ""
}

// APIError représente une réponse d'erreur de l'API (status >= 400).
// L'API renvoie toujours ses erreurs sous la forme {"error": "message"}.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return e.Message
}

// do est le cœur du package : toutes les méthodes passent par lui.
//   - body : la valeur à envoyer en JSON (nil = pas de body)
//   - out  : où décoder la réponse JSON (nil = on ignore la réponse)
func (c *Client) do(method, path string, body, out any) error {
	// 1. Encoder le body en JSON
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(data)
	}

	// 2. Construire la requête
	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	// 3. Envoyer
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("serveur injoignable : %w", err)
	}
	defer resp.Body.Close()

	// 4. Erreur côté API : on lit {"error": "..."} pour avoir le message
	if resp.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&e)
		if e.Error == "" {
			e.Error = resp.Status // ex. "404 Not Found" si le body n'était pas du JSON
		}
		return &APIError{Status: resp.StatusCode, Message: e.Error}
	}

	// 5. Succès : décoder la réponse si on en veut une
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}
