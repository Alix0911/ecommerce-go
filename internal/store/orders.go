package store

import (
	"database/sql"
	"errors"

	"shop/internal/ids"
	"shop/internal/models"
)

var (
	ErrUnknownUser    = errors.New("utilisateur introuvable")
	ErrUnknownProduct = errors.New("produit introuvable")
)

// OrderLine : un produit et sa quantité, pour une commande créée par un admin.
type OrderLine struct {
	ProductRef string
	Quantity   int64
}

// CreateOrderFromBasket transforme un panier payé en commande, dans une transaction :
// la commande, ses lignes (avec le prix TTC du moment) et le passage du panier à 'paid'
// réussissent ou échouent ensemble. Le prochain GetOrCreateOpenBasket créera un panier neuf.
func CreateOrderFromBasket(db *sql.DB, basketID, userID int64, cardLast4, paymentID string) (string, error) {
	ref, err := ids.New("CMD")
	if err != nil {
		return "", err
	}

	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback() // sans effet après un Commit réussi

	var orderID int64
	err = tx.QueryRow(
		`INSERT INTO orders (ref, user_id, basket_id, status, card_last4, payment_id)
		 VALUES ($1, $2, $3, 'paid', $4, $5) RETURNING id`,
		ref, userID, basketID, cardLast4, paymentID,
	).Scan(&orderID)
	if err != nil {
		return "", err
	}

	_, err = tx.Exec(
		`INSERT INTO order_items (order_id, product_id, quantity, unit_price_ttc)
		 SELECT $1::bigint, p.id, bi.quantity, `+ttcExpr+`
		 FROM basket_items bi JOIN products p ON p.id = bi.product_id
		 WHERE bi.basket_id = $2`,
		orderID, basketID,
	)
	if err != nil {
		return "", err
	}

	if _, err := tx.Exec(`UPDATE baskets SET status = 'paid' WHERE id = $1`, basketID); err != nil {
		return "", err
	}
	return ref, tx.Commit()
}

// CreateOrder crée une commande pour un client, avec le statut choisi par l'admin.
// reason vaut nil sauf pour une commande annulée.
func CreateOrder(db *sql.DB, userID int64, status string, reason *string, lines []OrderLine) (string, error) {
	ref, err := ids.New("CMD")
	if err != nil {
		return "", err
	}

	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// INSERT ... SELECT FROM users : aucune ligne insérée si le client n'existe pas
	var orderID int64
	err = tx.QueryRow(
		`INSERT INTO orders (ref, user_id, status, cancel_reason)
		 SELECT $1::text, id, $3::text, $4::text FROM users WHERE id = $2
		 RETURNING id`,
		ref, userID, status, reason,
	).Scan(&orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrUnknownUser
	}
	if err != nil {
		return "", err
	}

	for _, l := range lines {
		res, err := tx.Exec(
			`INSERT INTO order_items (order_id, product_id, quantity, unit_price_ttc)
			 SELECT $1::bigint, id, $2::bigint, `+ttcExpr+` FROM products WHERE ref = $3`,
			orderID, l.Quantity, l.ProductRef,
		)
		if err != nil {
			return "", err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return "", ErrUnknownProduct
		}
	}
	return ref, tx.Commit()
}

// ListOrders renvoie les commandes d'un utilisateur, ou toutes si userID vaut 0,
// les plus récentes d'abord.
func ListOrders(db *sql.DB, userID int64) ([]models.Order, error) {
	// Une seule requête : une ligne par produit commandé. Les lignes d'une même
	// commande se suivent (ORDER BY o.id), on les regroupe en parcourant le résultat.
	rows, err := db.Query(
		`SELECT o.id, o.ref, u.email, o.status, COALESCE(o.cancel_reason, ''),
		        COALESCE(o.card_last4, ''), o.refunded_at IS NOT NULL, o.created_at,
		        p.ref, p.name, oi.unit_price_ttc, oi.quantity
		 FROM orders o
		 JOIN users u        ON u.id = o.user_id
		 JOIN order_items oi ON oi.order_id = o.id
		 JOIN products p     ON p.id = oi.product_id
		 WHERE $1::bigint = 0 OR o.user_id = $1
		 ORDER BY o.created_at DESC, o.id, p.name`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []models.Order{}
	var lastID int64
	for rows.Next() {
		var id int64
		var o models.Order
		var it models.OrderItem
		err := rows.Scan(&id, &o.Ref, &o.UserEmail, &o.Status, &o.CancelReason,
			&o.CardLast4, &o.Refunded, &o.CreatedAt,
			&it.ProductRef, &it.Name, &it.UnitPriceTTC, &it.Quantity)
		if err != nil {
			return nil, err
		}
		if id != lastID { // première ligne d'une nouvelle commande
			orders = append(orders, o)
			lastID = id
		}
		cur := &orders[len(orders)-1]
		it.LineTotalTTC = it.UnitPriceTTC * it.Quantity
		cur.Items = append(cur.Items, it)
		cur.TotalTTC += it.LineTotalTTC
	}
	return orders, rows.Err()
}

// OrderPayment : ce qu'il faut savoir pour annuler une commande.
type OrderPayment struct {
	PaymentID string // vide si la commande n'a pas été payée par carte (créée par un admin)
	TotalTTC  int64
	Refunded  bool
}

// GetOrderPayment renvoie le paiement d'une commande, ou ErrNotFound.
func GetOrderPayment(db *sql.DB, ref string) (*OrderPayment, error) {
	var p OrderPayment
	err := db.QueryRow(
		`SELECT COALESCE(o.payment_id, ''), o.refunded_at IS NOT NULL,
		        COALESCE((SELECT SUM(unit_price_ttc * quantity) FROM order_items WHERE order_id = o.id), 0)
		 FROM orders o WHERE o.ref = $1`,
		ref,
	).Scan(&p.PaymentID, &p.Refunded, &p.TotalTTC)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

// UpdateOrderStatus change le statut. reason vaut nil sauf pour une annulation :
// la raison d'une ancienne annulation est donc effacée si la commande repart.
// refunded : le paiement vient d'être remboursé, on note la date.
// Renvoie false si la commande n'existe pas.
func UpdateOrderStatus(db *sql.DB, ref, status string, reason *string, refunded bool) (bool, error) {
	res, err := db.Exec(
		`UPDATE orders
		 SET status = $2, cancel_reason = $3,
		     refunded_at = CASE WHEN $4::boolean THEN now() ELSE refunded_at END
		 WHERE ref = $1`,
		ref, status, reason, refunded,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// HasOrderForPayment indique si une commande est liée à ce paiement Stripe (pi_...).
func HasOrderForPayment(db *sql.DB, paymentID string) (bool, error) {
	var exists bool
	err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM orders WHERE payment_id = $1)`, paymentID).Scan(&exists)
	return exists, err
}

// DeleteOrder supprime une commande et ses lignes (ON DELETE CASCADE).
// Si elle était payée et pas remboursée, son paiement n'est plus lié à aucune commande :
// il sera remboursé automatiquement (voir payment.WatchOrphans).
// Renvoie false si la commande n'existe pas.
func DeleteOrder(db *sql.DB, ref string) (bool, error) {
	res, err := db.Exec(`DELETE FROM orders WHERE ref = $1`, ref)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
