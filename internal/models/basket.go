package models

type BasketItem struct {
	ProductRef   string `json:"product_ref"`
	Name         string `json:"name"`
	UnitPriceTTC int64  `json:"unit_price_ttc"`
	Quantity     int64  `json:"quantity"`
	LineTotalTTC int64  `json:"line_total_ttc"`
}

type Basket struct {
	ID       int64        `json:"-"`
	Ref      string       `json:"ref"`
	Status   string       `json:"status"`
	Items    []BasketItem `json:"items"`
	TotalTTC int64        `json:"total_ttc"`
}
