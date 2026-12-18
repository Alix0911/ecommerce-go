package payment

import (
	"testing"
	"time"
)

var now = time.Date(2026, time.December, 18, 0, 0, 0, 0, time.UTC)

func TestParseCard(t *testing.T) {
	card, err := ParseCard("4242 4242 4242 4242", "12/26", "123", now)
	if err != nil {
		t.Fatalf("carte valide refusée : %v", err)
	}
	if card.PaymentMethod != "pm_card_visa" || card.Last4 != "4242" {
		t.Errorf("carte = %+v", card)
	}

	bad := []struct{ number, expiry, cvc string }{
		{"4242 4242 4242", "12/26", "123"},   // trop court
		{"4242424242424241", "12/26", "123"}, // pas une carte de test
		{"4242424242424242", "11/26", "123"}, // expirée le mois dernier
		{"4242424242424242", "13/27", "123"}, // mois impossible
		{"4242424242424242", "1226", "123"},  // pas de /
		{"4242424242424242", "12/26", "12"},  // CVC trop court
		{"4242424242424242", "12/26", "12a"}, // CVC non numérique
		{"424242424242424a", "12/26", "123"}, // lettre dans le numéro
	}
	for _, c := range bad {
		if _, err := ParseCard(c.number, c.expiry, c.cvc, now); err == nil {
			t.Errorf("ParseCard(%q, %q, %q) : une erreur était attendue", c.number, c.expiry, c.cvc)
		}
	}
}
