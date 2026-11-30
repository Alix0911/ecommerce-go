package apiclient

import (
	"net/url"

	"shop/internal/models"
)

// Toutes les routes du panier renvoient le panier complet à jour :
// chaque méthode renvoie donc un *models.Basket, prêt à être affiché.

// GetBasket renvoie le panier ouvert de l'utilisateur connecté (créé s'il n'existe pas).
func (c *Client) GetBasket() (*models.Basket, error) {
	return c.basketRequest("GET", "/api/basket", nil)
}

// AddToBasket ajoute qty exemplaires d'un produit (les quantités s'additionnent).
func (c *Client) AddToBasket(productRef string, qty int64) (*models.Basket, error) {
	body := map[string]any{"product_ref": productRef, "quantity": qty}
	return c.basketRequest("POST", "/api/basket/items", body)
}

// SetBasketQuantity remplace la quantité d'un produit (0 = le retirer).
func (c *Client) SetBasketQuantity(productRef string, qty int64) (*models.Basket, error) {
	body := map[string]int64{"quantity": qty}
	return c.basketRequest("PUT", "/api/basket/items/"+url.PathEscape(productRef), body)
}

// RemoveFromBasket retire un produit du panier.
func (c *Client) RemoveFromBasket(productRef string) (*models.Basket, error) {
	return c.basketRequest("DELETE", "/api/basket/items/"+url.PathEscape(productRef), nil)
}

// ClearBasket vide le panier.
func (c *Client) ClearBasket() (*models.Basket, error) {
	return c.basketRequest("DELETE", "/api/basket", nil)
}

func (c *Client) basketRequest(method, path string, body any) (*models.Basket, error) {
	var b models.Basket
	if err := c.do(method, path, body, &b); err != nil {
		return nil, err
	}
	return &b, nil
}
