package store

import (
	"database/sql"
	"errors"
	"strings"

	"shop/internal/ids"
	"shop/internal/models"
)

const ttcExpr = `(price_ht * (100 + vat_rate) + 50) / 100`

const productColumns = `id, ref, name, description, category, price_ht, vat_rate, ` +
	ttcExpr + ` AS price_ttc, created_at`

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(sc scanner) (*models.Product, error) {
	var p models.Product
	err := sc.Scan(&p.ID, &p.Ref, &p.Name, &p.Description, &p.Category,
		&p.PriceHT, &p.VATRate, &p.PriceTTC, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func GetProductByRef(db *sql.DB, ref string) (*models.Product, error) {
	row := db.QueryRow(`SELECT `+productColumns+` FROM products WHERE ref = ?`, ref)
	p, err := scanProduct(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func CreateProduct(db *sql.DB, name, description, category string, priceHT, vatRate int64) (*models.Product, error) {

	for attempt := 0; attempt < 3; attempt++ {
		ref, err := ids.New("PDT")
		if err != nil {
			return nil, err
		}
		_, err = db.Exec(
			`INSERT INTO products (ref, name, description, category, price_ht, vat_rate)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			ref, name, description, category, priceHT, vatRate,
		)
		if isUniqueViolation(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return GetProductByRef(db, ref)
	}
	return nil, errors.New("impossible de générer une référence unique")
}

// ProductFilter : un pointeur nil = critère absent
type ProductFilter struct {
	Query    string
	Category string
	MinHT    *int64
	MaxHT    *int64
	MinTTC   *int64
	MaxTTC   *int64
}

func SearchProducts(db *sql.DB, f ProductFilter) ([]models.Product, error) {
	var conds []string
	var args []any

	if f.Query != "" {
		conds = append(conds, "(name LIKE ? OR description LIKE ?)")
		like := "%" + f.Query + "%"
		args = append(args, like, like)
	}
	if f.Category != "" {
		conds = append(conds, "category = ?")
		args = append(args, f.Category)
	}

	addRange := func(cond string, v *int64) {
		if v != nil {
			conds = append(conds, cond)
			args = append(args, *v)
		}
	}
	addRange("price_ht >= ?", f.MinHT)
	addRange("price_ht <= ?", f.MaxHT)
	addRange(ttcExpr+" >= ?", f.MinTTC)
	addRange(ttcExpr+" <= ?", f.MaxTTC)

	query := `SELECT ` + productColumns + ` FROM products`
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY name"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, *p)
	}
	return products, rows.Err()
}

func CountProducts(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM products`).Scan(&n)
	return n, err
}