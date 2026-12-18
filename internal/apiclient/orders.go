package apiclient

import (
	"net/url"

	"shop/internal/models"
)

// CardInput : la carte saisie dans le CLI, envoyée à POST /api/basket/pay.
type CardInput struct {
	CardNumber string `json:"card_number"`
	Expiry     string `json:"expiry"` // MM/AA
	CVC        string `json:"cvc"`
}

// PayBasket paie le panier ouvert et renvoie la référence de la commande créée (CMD-XXXXXX).
func (c *Client) PayBasket(card CardInput) (string, error) {
	var out struct {
		Ref string `json:"ref"`
	}
	err := c.do("POST", "/api/basket/pay", card, &out)
	return out.Ref, err
}

// MyOrders renvoie les commandes de l'utilisateur connecté.
func (c *Client) MyOrders() ([]models.Order, error) {
	var orders []models.Order
	err := c.do("GET", "/api/orders", nil, &orders)
	return orders, err
}

// ListOrders renvoie toutes les commandes (admin).
func (c *Client) ListOrders() ([]models.Order, error) {
	var orders []models.Order
	err := c.do("GET", "/api/admin/orders", nil, &orders)
	return orders, err
}

// NewOrderItem / NewOrder : les champs envoyés à POST /api/admin/orders.
// Reason n'est utilisée que si Status vaut "cancelled".
type NewOrderItem struct {
	ProductRef string `json:"product_ref"`
	Quantity   int64  `json:"quantity"`
}

type NewOrder struct {
	UserID int64          `json:"user_id"`
	Status string         `json:"status"`
	Reason string         `json:"reason"`
	Items  []NewOrderItem `json:"items"`
}

// CreateOrder crée une commande pour un client (admin) et renvoie sa référence.
func (c *Client) CreateOrder(o NewOrder) (string, error) {
	var out struct {
		Ref string `json:"ref"`
	}
	err := c.do("POST", "/api/admin/orders", o, &out)
	return out.Ref, err
}

// SetOrderStatus change le statut d'une commande (admin).
func (c *Client) SetOrderStatus(ref, status, reason string) error {
	body := map[string]string{"status": status, "reason": reason}
	return c.do("PUT", "/api/admin/orders/"+url.PathEscape(ref)+"/status", body, nil)
}

// DeleteOrder supprime une commande (admin).
func (c *Client) DeleteOrder(ref string) error {
	return c.do("DELETE", "/api/admin/orders/"+url.PathEscape(ref), nil, nil)
}
