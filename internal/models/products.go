package models

type Product struct {
	ID          int64  `json:"id"`
	Ref         string `json:"ref"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceHT     int64  `json:"price_ht"`  
	VATRate     int64  `json:"vat_rate"`  
	PriceTTC    int64  `json:"price_ttc"` 
	CreatedAt   string `json:"created_at"`
}