// Package format convertit les montants entre centimes (API) et euros (affichage / saisie),
// et met en forme les commandes pour les CLI client et admin.
package format

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"shop/internal/models"
)

// Euros formate des centimes : 4410 -> "44,10 €"
func Euros(cents int64) string {
	return fmt.Sprintf("%d,%02d €", cents/100, cents%100)
}

// ParseEuros convertit "12,50" ou "12.50" ou "12" en centimes (1250),
// sans passer par un float (pas d'erreur d'arrondi).
func ParseEuros(s string) (int64, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	errFormat := errors.New("prix invalide (ex. 12,50)")

	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(frac) > 2 {
		return 0, errFormat
	}
	for len(frac) < 2 {
		frac += "0" // "12.5" -> 50 centimes
	}
	e, err1 := strconv.ParseInt(whole, 10, 64)
	c, err2 := strconv.ParseInt(frac, 10, 64)
	if err1 != nil || err2 != nil || e < 0 || c < 0 {
		return 0, errFormat
	}
	return e*100 + c, nil
}

// OptionalEuros : comme ParseEuros, mais une saisie vide renvoie nil
// (utile pour les filtres de recherche facultatifs).
func OptionalEuros(s string) (*int64, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	v, err := ParseEuros(s)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// OrderStatuses : les statuts de commande, dans l'ordre de leur cycle de vie.
var OrderStatuses = []string{"pending", "paid", "shipping", "delivered", "cancelled"}

// OrderStatus traduit un statut de l'API : "shipping" -> "en cours de livraison".
func OrderStatus(s string) string {
	switch s {
	case "pending":
		return "en attente"
	case "paid":
		return "payé"
	case "shipping":
		return "en cours de livraison"
	case "delivered":
		return "livré"
	case "cancelled":
		return "annulé"
	}
	return s
}

// Date : "18/12/2026 14:33", à l'heure locale.
func Date(o models.Order) string {
	return o.CreatedAt.Local().Format("02/01/2006 15:04")
}

// OrderDetail : les produits de la commande, puis la raison d'annulation ou la carte utilisée.
func OrderDetail(o models.Order) string {
	s := ""
	for _, it := range o.Items {
		s += fmt.Sprintf("  %d × %s (%s)  %s\n", it.Quantity, it.Name, it.ProductRef, Euros(it.LineTotalTTC))
	}
	if o.Status == "cancelled" {
		s += "  Raison de l'annulation : " + o.CancelReason + "\n"
	}
	if o.CardLast4 != "" {
		s += "  Payée par carte •••• " + o.CardLast4
		if o.Refunded {
			s += " — remboursée"
		}
		s += "\n"
	}
	return s
}
