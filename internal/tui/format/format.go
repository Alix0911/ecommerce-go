// Package format convertit les montants entre centimes (API) et euros (affichage / saisie).
package format

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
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
