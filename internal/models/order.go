package models

import "time"

type OrderItem struct {
	ProductRef   string `json:"product_ref"`
	Name         string `json:"name"`
	UnitPriceTTC int64  `json:"unit_price_ttc"`
	Quantity     int64  `json:"quantity"`
	LineTotalTTC int64  `json:"line_total_ttc"`
}

// Status : pending, paid, shipping, delivered ou cancelled (CancelReason est alors rempli).
type Order struct {
	Ref          string      `json:"ref"`
	UserEmail    string      `json:"user_email"`
	Status       string      `json:"status"`
	CancelReason string      `json:"cancel_reason,omitempty"`
	CardLast4    string      `json:"card_last4,omitempty"`
	Refunded     bool        `json:"refunded"` // paiement remboursé chez Stripe
	CreatedAt    time.Time   `json:"created_at"`
	Items        []OrderItem `json:"items"`
	TotalTTC     int64       `json:"total_ttc"`
}
