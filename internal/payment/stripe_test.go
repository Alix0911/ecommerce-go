package payment

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"
)

// fakeStripe démarre un faux serveur Stripe et renvoie un client Stripe qui l'appelle.
func fakeStripe(t *testing.T, handler http.HandlerFunc) *Stripe {
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	s, err := NewStripe("sk_test_faux")
	if err != nil {
		t.Fatal(err)
	}
	s.baseURL = srv.URL
	return s
}

func TestChargeDeclined(t *testing.T) {
	s := fakeStripe(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		fmt.Fprint(w, `{"error": {"type": "card_error", "decline_code": "insufficient_funds", "message": "Your card has insufficient funds."}}`)
	})

	_, err := s.Charge(1000, "pm_card_chargeDeclinedInsufficientFunds", "BSK-TEST01")
	var declined *DeclinedError
	if !errors.As(err, &declined) || declined.Message != "fonds insuffisants" {
		t.Fatalf("erreur = %v, attendu un refus « fonds insuffisants »", err)
	}
}

func TestChargeSendsMetadata(t *testing.T) {
	s := fakeStripe(t, func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.PostForm.Get("metadata[source]") != source || r.PostForm.Get("metadata[basket]") != "BSK-TEST01" {
			t.Errorf("metadata = %v", r.PostForm)
		}
		fmt.Fprint(w, `{"id": "pi_ok", "status": "succeeded"}`)
	})

	id, err := s.Charge(1000, "pm_card_visa", "BSK-TEST01")
	if err != nil || id != "pi_ok" {
		t.Fatalf("Charge = %q, %v", id, err)
	}
}

func TestRefundOrphans(t *testing.T) {
	now := time.Date(2026, time.December, 18, 12, 0, 0, 0, time.UTC)
	var refunds []string

	s := fakeStripe(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/v1/payment_intents":
			// La fenêtre demandée doit finir 24 h avant maintenant.
			if got := r.URL.Query().Get("created[lte]"); got != strconv.FormatInt(now.Add(-24*time.Hour).Unix(), 10) {
				t.Errorf("created[lte] = %s", got)
			}
			// 2 pages, pour vérifier que la pagination est suivie.
			if r.URL.Query().Get("starting_after") == "" {
				fmt.Fprint(w, `{"has_more": true, "data": [
					{"id": "pi_linked",   "status": "succeeded", "amount": 100, "metadata": {"source": "ecommerce-go"}},
					{"id": "pi_refunded", "status": "succeeded", "amount": 100, "metadata": {"source": "ecommerce-go"}, "latest_charge": {"amount_refunded": 100}}
				]}`)
				return
			}
			fmt.Fprint(w, `{"has_more": false, "data": [
				{"id": "pi_orphan", "status": "succeeded", "amount": 100, "metadata": {"source": "ecommerce-go", "basket": "BSK-ORPHAN"}},
				{"id": "pi_other",  "status": "succeeded", "amount": 100, "metadata": {}},
				{"id": "pi_failed", "status": "requires_payment_method", "amount": 100, "metadata": {"source": "ecommerce-go"}}
			]}`)
		case r.Method == "POST" && r.URL.Path == "/v1/refunds":
			r.ParseForm()
			refunds = append(refunds, r.PostForm.Get("payment_intent"))
			if r.Header.Get("Idempotency-Key") == "" {
				t.Error("remboursement sans clé d'idempotence")
			}
			fmt.Fprint(w, `{"id": "re_1"}`)
		default:
			t.Errorf("requête inattendue : %s %s", r.Method, r.URL.Path)
		}
	})

	hasOrder := func(id string) (bool, error) { return id == "pi_linked", nil }
	refunded, err := s.RefundOrphans(hasOrder, 24*time.Hour, now)
	if err != nil {
		t.Fatal(err)
	}
	// Seul l'orphelin est remboursé : pas celui qui a une commande, ni le déjà remboursé,
	// ni celui d'un autre projet (sans metadata), ni le paiement échoué.
	if !slices.Equal(refunds, []string{"pi_orphan"}) || len(refunded) != 1 || refunded[0].Basket != "BSK-ORPHAN" {
		t.Fatalf("remboursements = %v, %+v", refunds, refunded)
	}
}

func TestRefundOrphansDatabaseDown(t *testing.T) {
	s := fakeStripe(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			t.Error("remboursement alors que la base est injoignable")
		}
		fmt.Fprint(w, `{"has_more": false, "data": [
			{"id": "pi_x", "status": "succeeded", "amount": 100, "metadata": {"source": "ecommerce-go"}}
		]}`)
	})

	hasOrder := func(string) (bool, error) { return false, errors.New("base injoignable") }
	if _, err := s.RefundOrphans(hasOrder, 24*time.Hour, time.Now()); err == nil {
		t.Fatal("une erreur était attendue")
	}
}

func TestRefundAlreadyRefunded(t *testing.T) {
	s := fakeStripe(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error": {"type": "invalid_request_error", "code": "charge_already_refunded", "message": "Charge ch_1 has already been refunded."}}`)
	})
	if err := s.Refund("pi_1", "test"); err != nil {
		t.Fatalf("un paiement déjà remboursé ne doit pas être une erreur : %v", err)
	}
}
