package client

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/payment"
	"shop/internal/tui/format"
	"shop/internal/tui/style"
)

// Écran "Paiement" : ouvert depuis le panier (touche p).
// La carte est vérifiée dans le formulaire, puis par le serveur, qui encaisse chez Stripe.

// testCardsHelp : les cartes de test Stripe reconnues (voir internal/payment/card.go).
const testCardsHelp = `Cartes de test Stripe (expiration future, CVC au choix) :
  4242 4242 4242 4242  acceptée
  5555 5555 5555 4444  acceptée (Mastercard)
  4000 0000 0000 0002  refusée
  4000 0000 0000 9995  fonds insuffisants`

type openPaymentMsg struct{ basket *models.Basket }
type paidMsg struct{ ref string }
type payErrorMsg struct{ err error }

func payCmd(api *apiclient.Client, card apiclient.CardInput) tea.Cmd {
	return func() tea.Msg {
		ref, err := api.PayBasket(card)
		if err != nil {
			return payErrorMsg{err}
		}
		return paidMsg{ref}
	}
}

type paymentModel struct {
	api    *apiclient.Client
	basket *models.Basket
	card   apiclient.CardInput
	form   *huh.Form
	paying bool
	err    string
}

func newPayment(api *apiclient.Client, b *models.Basket) (paymentModel, tea.Cmd) {
	m := paymentModel{api: api, basket: b}
	m.form = buildPaymentForm(m.card, b.TotalTTC)
	return m, m.form.Init()
}

func buildPaymentForm(card apiclient.CardInput, total int64) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("number").Title("Numéro de carte").
				Placeholder("4242 4242 4242 4242").Value(&card.CardNumber).Validate(payment.CheckNumber),
			huh.NewInput().Key("expiry").Title("Date d'expiration").
				Placeholder("MM/AA").Value(&card.Expiry).
				Validate(func(s string) error { return payment.CheckExpiry(s, time.Now()) }),
			huh.NewInput().Key("cvc").Title("CVC").Placeholder("3 chiffres").
				EchoMode(huh.EchoModePassword).Validate(payment.CheckCVC),
			huh.NewConfirm().Key("ok").Title("Payer "+format.Euros(total)+" ?").
				Affirmative("Payer").Negative("Annuler"),
		),
	).WithShowHelp(false)
}

func (m paymentModel) update(msg tea.Msg) (paymentModel, tea.Cmd) {
	switch msg := msg.(type) {
	case payErrorMsg:
		// ex. "paiement refusé : fonds insuffisants" : on garde la carte, sauf le CVC
		m.paying = false
		m.err = msg.err.Error()
		m.card.CVC = ""
		m.form = buildPaymentForm(m.card, m.basket.TotalTTC)
		return m, m.form.Init()

	case tea.KeyPressMsg:
		if msg.String() == "esc" && !m.paying {
			return m, goTo(screenBasket)
		}
	}
	if m.paying {
		return m, nil
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}
	if !m.form.GetBool("ok") {
		return m, goTo(screenBasket)
	}

	m.card = apiclient.CardInput{
		CardNumber: m.form.GetString("number"),
		Expiry:     m.form.GetString("expiry"),
		CVC:        m.form.GetString("cvc"),
	}
	m.paying = true
	m.err = ""
	return m, payCmd(m.api, m.card)
}

func (m paymentModel) view() string {
	s := "Paiement du panier " + m.basket.Ref + " : " + format.Euros(m.basket.TotalTTC) + " TTC\n\n"
	if m.paying {
		return s + "Paiement en cours…\n"
	}
	s += m.form.View()
	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err)
	}
	return s + "\n\n" + style.Help.Render(testCardsHelp) + "\n\n" +
		style.Help.Render("entrée : champ suivant / valider • esc : retour au panier")
}
