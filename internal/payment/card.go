// Package payment valide la carte saisie et encaisse le paiement chez Stripe, en mode test.
package payment

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// Stripe refuse les numéros de carte envoyés par un serveur : il faut lui passer
// un moyen de paiement de test (pm_card_...). On traduit donc la carte de test
// saisie dans le CLI vers celui qui lui correspond.
// Source : https://docs.stripe.com/testing
var testCards = map[string]string{
	"4242424242424242": "pm_card_visa",                            // acceptée
	"5555555555554444": "pm_card_mastercard",                      // acceptée
	"4000000000000002": "pm_card_chargeDeclined",                  // refusée
	"4000000000009995": "pm_card_chargeDeclinedInsufficientFunds", // fonds insuffisants
}

// Card : ce qu'on garde de la carte une fois validée.
// Le numéro complet et le CVC ne sont ni stockés ni envoyés à Stripe.
type Card struct {
	PaymentMethod string // ex. "pm_card_visa"
	Last4         string // affiché dans la commande
}

// ParseCard vérifie le numéro (16 chiffres, espaces acceptés), l'expiration (MM/AA,
// pas dépassée à la date now) et le CVC (3 chiffres).
func ParseCard(number, expiry, cvc string, now time.Time) (Card, error) {
	if err := CheckNumber(number); err != nil {
		return Card{}, err
	}
	if err := CheckExpiry(expiry, now); err != nil {
		return Card{}, err
	}
	if err := CheckCVC(cvc); err != nil {
		return Card{}, err
	}

	digits := strings.ReplaceAll(number, " ", "")
	pm, ok := testCards[digits]
	if !ok {
		return Card{}, errors.New("carte inconnue : en mode test, utilisez une carte de test Stripe (ex. 4242 4242 4242 4242)")
	}
	return Card{PaymentMethod: pm, Last4: digits[12:]}, nil
}

// CheckNumber : 16 chiffres, espaces acceptés.
func CheckNumber(number string) error {
	digits := strings.ReplaceAll(strings.TrimSpace(number), " ", "")
	if len(digits) != 16 || !allDigits(digits) {
		return errors.New("le numéro de carte doit contenir 16 chiffres")
	}
	return nil
}

// CheckExpiry : format MM/AA, la carte reste valable jusqu'à la fin du mois indiqué.
func CheckExpiry(expiry string, now time.Time) error {
	mm, yy, ok := strings.Cut(strings.TrimSpace(expiry), "/")
	month, err1 := strconv.Atoi(mm)
	year, err2 := strconv.Atoi(yy)
	if !ok || len(mm) != 2 || len(yy) != 2 || err1 != nil || err2 != nil || month < 1 || month > 12 {
		return errors.New("date d'expiration invalide (format MM/AA)")
	}
	year += 2000
	if year < now.Year() || (year == now.Year() && month < int(now.Month())) {
		return errors.New("la carte est expirée")
	}
	return nil
}

// CheckCVC : 3 chiffres.
func CheckCVC(cvc string) error {
	cvc = strings.TrimSpace(cvc)
	if len(cvc) != 3 || !allDigits(cvc) {
		return errors.New("le CVC doit contenir 3 chiffres")
	}
	return nil
}

func allDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
