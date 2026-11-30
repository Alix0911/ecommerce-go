package apiclient

import "shop/internal/models"

// NewProduct : les champs envoyés à POST /api/admin/products.
// Les prix sont en centimes, le taux de TVA en pourcentage entier (20 = 20 %).
type NewProduct struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceHT     int64  `json:"price_ht"`
	VATRate     int64  `json:"vat_rate"`
}

// CreateProduct crée un produit (réservé aux admins, sinon l'API renvoie 403).
func (c *Client) CreateProduct(p NewProduct) (*models.Product, error) {
	var created models.Product
	if err := c.do("POST", "/api/admin/products", p, &created); err != nil {
		return nil, err
	}
	return &created, nil
}
