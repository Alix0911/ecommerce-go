package apiclient

import (
	"net/url"
	"strconv"

	"shop/internal/models"
)

// ProductSearch : les critères de recherche. Une valeur vide / nil = critère ignoré.
// Les prix sont en centimes, comme dans l'API.
type ProductSearch struct {
	Query    string
	Category string
	MinHT    *int64
	MaxHT    *int64
	MinTTC   *int64
	MaxTTC   *int64
}

// SearchProducts appelle GET /api/products?q=...&category=...&min_ttc=...
func (c *Client) SearchProducts(s ProductSearch) ([]models.Product, error) {
	// url.Values construit la query string et échappe les caractères spéciaux
	// (espaces, accents, &...) : "q=café crème" devient "q=caf%C3%A9+cr%C3%A8me".
	q := url.Values{}
	if s.Query != "" {
		q.Set("q", s.Query)
	}
	if s.Category != "" {
		q.Set("category", s.Category)
	}
	setInt := func(name string, v *int64) {
		if v != nil {
			q.Set(name, strconv.FormatInt(*v, 10))
		}
	}
	setInt("min_ht", s.MinHT)
	setInt("max_ht", s.MaxHT)
	setInt("min_ttc", s.MinTTC)
	setInt("max_ttc", s.MaxTTC)

	path := "/api/products"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}

	var products []models.Product
	if err := c.do("GET", path, nil, &products); err != nil {
		return nil, err
	}
	return products, nil
}

// GetProduct renvoie un produit par sa référence (PDT-XXXXXX).
func (c *Client) GetProduct(ref string) (*models.Product, error) {
	var p models.Product
	// PathEscape : la ref est insérée dans l'URL, on l'échappe par sécurité.
	if err := c.do("GET", "/api/products/"+url.PathEscape(ref), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
