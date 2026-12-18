package payment

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// source : marque posée sur chaque paiement créé par cette application (metadata Stripe).
// Le compte Stripe peut servir à d'autres projets : on ne rembourse jamais
// un paiement qui ne porte pas cette marque.
const source = "ecommerce-go"

// Stripe appelle l'API Stripe directement avec net/http (pas de SDK).
type Stripe struct {
	key     string
	baseURL string // "https://api.stripe.com", remplacé par un faux serveur dans les tests
	http    *http.Client
}

// NewStripe n'accepte qu'une clé de test : avec une clé live, on débiterait de vraies cartes.
func NewStripe(key string) (*Stripe, error) {
	if !strings.HasPrefix(key, "sk_test_") && !strings.HasPrefix(key, "rk_test_") {
		return nil, errors.New("STRIPE_SECRET_KEY doit être une clé de test (sk_test_...)")
	}
	return &Stripe{key: key, baseURL: "https://api.stripe.com", http: &http.Client{Timeout: 15 * time.Second}}, nil
}

// DeclinedError : la carte a été refusée (fonds insuffisants, carte bloquée...).
// L'API la renvoie au client, contrairement aux autres erreurs.
type DeclinedError struct{ Message string }

func (e *DeclinedError) Error() string { return e.Message }

// ErrAlreadyRefunded : Stripe signale que ce paiement est déjà remboursé.
var ErrAlreadyRefunded = errors.New("paiement déjà remboursé")

// stripeError : le corps d'une réponse d'erreur de Stripe.
type stripeError struct {
	Type        string `json:"type"`
	Code        string `json:"code"`
	DeclineCode string `json:"decline_code"`
	Message     string `json:"message"`
}

// call envoie une requête à Stripe et décode la réponse JSON dans out.
// form est envoyé dans le corps pour un POST, dans l'URL pour un GET.
// idempotencyKey (facultative) : si la même requête est renvoyée avec la même clé,
// Stripe ne la rejoue pas, il renvoie le premier résultat.
func (s *Stripe) call(method, path string, form url.Values, idempotencyKey string, out any) error {
	target := s.baseURL + path
	var body *strings.Reader
	if method == "GET" {
		target += "?" + form.Encode()
		body = strings.NewReader("")
	} else {
		body = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequest(method, target, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.key)
	if method != "GET" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := s.http.Do(req)
	if err != nil {
		return fmt.Errorf("stripe injoignable : %w", err)
	}
	defer resp.Body.Close()

	// La réponse est soit l'objet demandé, soit {"error": {...}} : on la lit une fois
	// (RawMessage garde le JSON brut), puis on regarde si c'est une erreur.
	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return fmt.Errorf("réponse stripe illisible : %w", err)
	}
	var failure struct {
		Error *stripeError `json:"error"`
	}
	json.Unmarshal(raw, &failure)
	if failure.Error != nil {
		if failure.Error.Code == "charge_already_refunded" {
			return ErrAlreadyRefunded
		}
		if failure.Error.Type == "card_error" {
			return &DeclinedError{declineMessage(failure.Error.DeclineCode, failure.Error.Message)}
		}
		return fmt.Errorf("stripe : %s", failure.Error.Message)
	}
	return json.Unmarshal(raw, out)
}

// Charge crée un PaymentIntent et le confirme aussitôt (confirm=true) :
// le paiement est accepté ou refusé dans la même requête.
// amount est en centimes. Renvoie l'identifiant Stripe du paiement (pi_...).
func (s *Stripe) Charge(amount int64, paymentMethod, basketRef string) (string, error) {
	form := url.Values{
		"amount":                 {strconv.FormatInt(amount, 10)},
		"currency":               {"eur"},
		"payment_method": {paymentMethod},
		"confirm":        {"true"},
		// Les moyens de paiement acceptés se règlent dans le tableau de bord Stripe.
		// allow_redirects=never : pas de moyen de paiement qui redirige vers un site
		// (impossible dans un terminal), donc pas d'URL de retour à fournir.
		"automatic_payment_methods[enabled]":         {"true"},
		"automatic_payment_methods[allow_redirects]": {"never"},
		"description":      {"Panier " + basketRef},
		"metadata[source]": {source},
		"metadata[basket]": {basketRef},
	}
	var pi struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := s.call("POST", "/v1/payment_intents", form, "", &pi); err != nil {
		return "", err
	}
	if pi.Status != "succeeded" {
		return "", fmt.Errorf("stripe : paiement %s dans l'état %q", pi.ID, pi.Status)
	}
	return pi.ID, nil
}

// Payment : un paiement réussi de cette application, tel que Stripe le connaît.
type Payment struct {
	ID       string
	Basket   string // la référence du panier, gardée dans les metadata
	Amount   int64
	Created  time.Time
	Refunded bool // déjà remboursé, même partiellement
}

// SucceededPayments liste les paiements réussis de cette application,
// créés entre from et to. Les paiements des autres projets du compte sont ignorés.
func (s *Stripe) SucceededPayments(from, to time.Time) ([]Payment, error) {
	form := url.Values{
		"created[gte]": {strconv.FormatInt(from.Unix(), 10)},
		"created[lte]": {strconv.FormatInt(to.Unix(), 10)},
		"limit":        {"100"},
		// remplace l'identifiant latest_charge par l'objet complet, pour savoir s'il est remboursé
		"expand[]": {"data.latest_charge"},
	}

	var payments []Payment
	for {
		// Stripe renvoie au plus 100 éléments par page ; has_more indique qu'il en reste.
		var page struct {
			HasMore bool `json:"has_more"`
			Data    []struct {
				ID       string            `json:"id"`
				Amount   int64             `json:"amount"`
				Created  int64             `json:"created"`
				Status   string            `json:"status"`
				Metadata map[string]string `json:"metadata"`
				Charge   *struct {
					AmountRefunded int64 `json:"amount_refunded"`
				} `json:"latest_charge"`
			} `json:"data"`
		}
		if err := s.call("GET", "/v1/payment_intents", form, "", &page); err != nil {
			return nil, err
		}

		for _, pi := range page.Data {
			if pi.Status != "succeeded" || pi.Metadata["source"] != source {
				continue
			}
			payments = append(payments, Payment{
				ID:       pi.ID,
				Basket:   pi.Metadata["basket"],
				Amount:   pi.Amount,
				Created:  time.Unix(pi.Created, 0),
				Refunded: pi.Charge != nil && pi.Charge.AmountRefunded > 0,
			})
		}
		if !page.HasMore || len(page.Data) == 0 {
			return payments, nil
		}
		form.Set("starting_after", page.Data[len(page.Data)-1].ID) // page suivante
	}
}

// Refund rembourse entièrement un paiement. La clé d'idempotence empêche un double
// remboursement si la même demande part deux fois ; un paiement déjà remboursé
// n'est pas une erreur (le résultat voulu est atteint).
func (s *Stripe) Refund(paymentID, reason string) error {
	form := url.Values{
		"payment_intent":   {paymentID},
		"metadata[source]": {source},
		"metadata[motif]":  {reason},
	}
	var refund struct {
		ID string `json:"id"`
	}
	err := s.call("POST", "/v1/refunds", form, "refund-"+paymentID, &refund)
	if errors.Is(err, ErrAlreadyRefunded) {
		return nil
	}
	return err
}

// declineMessage traduit les refus des cartes de test ; sinon, message de Stripe (en anglais).
func declineMessage(code, stripeMessage string) string {
	switch code {
	case "insufficient_funds":
		return "fonds insuffisants"
	case "generic_decline":
		return "carte refusée par la banque"
	}
	return stripeMessage
}
