package store

import (
	"database/sql"
	"errors"

	"shop/internal/ids"
	"shop/internal/models"
)

// GetOrCreateOpenBasket renvoie le panier ouvert de l'utilisateur, et le crée s'il n'existe pas.
// L'index unique idx_one_open_basket garantit un seul panier 'open' par utilisateur.
func GetOrCreateOpenBasket(db *sql.DB, userID int64) (*models.Basket, error) {
	for attempt := 0; attempt < 3; attempt++ {
		var b models.Basket
		err := db.QueryRow(
			`SELECT id, ref, status FROM baskets WHERE user_id = $1 AND status = 'open'`,
			userID,
		).Scan(&b.ID, &b.Ref, &b.Status)
		if err == nil {
			return &b, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		ref, err := ids.New("BSK")
		if err != nil {
			return nil, err
		}
		_, err = db.Exec(`INSERT INTO baskets (ref, user_id) VALUES ($1, $2)`, ref, userID)
		// violation d'unicité : soit la ref existe déjà, soit une requête concurrente
		// vient de créer le panier -> on recommence, le SELECT le retrouvera
		if err != nil && !isUniqueViolation(err) {
			return nil, err
		}
	}
	return nil, errors.New("impossible de créer le panier")
}

// LoadBasketItems remplit b.Items et b.TotalTTC.
// Le prix TTC est recalculé depuis products à chaque lecture (il n'est pas stocké dans le panier).
func LoadBasketItems(db *sql.DB, b *models.Basket) error {
	rows, err := db.Query(
		`SELECT p.ref, p.name, `+ttcExpr+` AS unit_ttc, bi.quantity
		 FROM basket_items bi
		 JOIN products p ON p.id = bi.product_id
		 WHERE bi.basket_id = $1
		 ORDER BY p.name`,
		b.ID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	b.Items = []models.BasketItem{}
	b.TotalTTC = 0
	for rows.Next() {
		var it models.BasketItem
		if err := rows.Scan(&it.ProductRef, &it.Name, &it.UnitPriceTTC, &it.Quantity); err != nil {
			return err
		}
		it.LineTotalTTC = it.UnitPriceTTC * it.Quantity
		b.TotalTTC += it.LineTotalTTC
		b.Items = append(b.Items, it)
	}
	return rows.Err()
}

// AddItem ajoute qty au produit ; si le produit est déjà dans le panier, les quantités s'additionnent.
// Renvoie false si la quantité totale dépasserait maxQty (rien n'est modifié dans ce cas).
func AddItem(db *sql.DB, basketID, productID, qty, maxQty int64) (bool, error) {
	// Le WHERE du DO UPDATE empêche la mise à jour si le total dépasse maxQty :
	// aucune ligne n'est alors modifiée et RowsAffected vaut 0.
	res, err := db.Exec(
		`INSERT INTO basket_items (basket_id, product_id, quantity)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (basket_id, product_id)
		 DO UPDATE SET quantity = basket_items.quantity + EXCLUDED.quantity
		 WHERE basket_items.quantity + EXCLUDED.quantity <= $4`,
		basketID, productID, qty, maxQty,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// SetItemQuantity remplace la quantité. Renvoie false si le produit n'est pas dans le panier.
func SetItemQuantity(db *sql.DB, basketID, productID, qty int64) (bool, error) {
	res, err := db.Exec(
		`UPDATE basket_items SET quantity = $3 WHERE basket_id = $1 AND product_id = $2`,
		basketID, productID, qty,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// RemoveItem retire un produit du panier. Renvoie false s'il n'y était pas.
func RemoveItem(db *sql.DB, basketID, productID int64) (bool, error) {
	res, err := db.Exec(
		`DELETE FROM basket_items WHERE basket_id = $1 AND product_id = $2`,
		basketID, productID,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ClearBasket vide le panier.
func ClearBasket(db *sql.DB, basketID int64) error {
	_, err := db.Exec(`DELETE FROM basket_items WHERE basket_id = $1`, basketID)
	return err
}
