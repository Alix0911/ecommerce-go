package admin

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/format"
	"shop/internal/tui/style"
)

// Formulaire "Changer le statut" d'une commande.

type openStatusFormMsg struct{ order models.Order }

func orderActionCmd(info string, op func() error) tea.Cmd {
	return func() tea.Msg {
		if err := op(); err != nil {
			return ordersErrorMsg{err}
		}
		return orderDoneMsg{info}
	}
}

// statusFields : le choix du statut, et la raison, demandée seulement pour « annulé ».
// Partagé avec le formulaire de création de commande.
// cancelNote (facultative) s'affiche sous le champ de la raison, ex. l'annonce du remboursement.
//
// status est un pointeur : la fonction qui masque le groupe de la raison
// doit lire la valeur choisie pendant que le formulaire est rempli.
func statusFields(status *string, cancelNote string) (*huh.Group, *huh.Group) {
	options := make([]huh.Option[string], 0, len(format.OrderStatuses))
	for _, st := range format.OrderStatuses {
		options = append(options, huh.NewOption(format.OrderStatus(st), st))
	}
	statusGroup := huh.NewGroup(
		huh.NewSelect[string]().Key("status").Title("Statut").Options(options...).Value(status),
	)
	reasonGroup := huh.NewGroup(
		huh.NewInput().Key("reason").Title("Raison de l'annulation").Description(cancelNote).
			Validate(func(s string) error {
				if strings.TrimSpace(s) == "" {
					return errors.New("la raison est obligatoire")
				}
				return nil
			}),
	).WithHideFunc(func() bool { return *status != "cancelled" })
	return statusGroup, reasonGroup
}

type statusFormModel struct {
	api    *apiclient.Client
	order  models.Order
	form   *huh.Form
	saving bool
	err    string
}

func newStatusForm(api *apiclient.Client, o models.Order) (statusFormModel, tea.Cmd) {
	m := statusFormModel{api: api, order: o}
	m.form = buildStatusForm(o)
	return m, m.form.Init()
}

func buildStatusForm(o models.Order) *huh.Form {
	status := o.Status // le statut actuel est présélectionné
	note := ""
	if o.CardLast4 != "" {
		note = "Valider rembourse " + format.Euros(o.TotalTTC) + " sur la carte •••• " + o.CardLast4 + " (Stripe)."
	}
	return huh.NewForm(statusFields(&status, note)).WithShowHelp(false)
}

func (m statusFormModel) update(msg tea.Msg) (statusFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case ordersErrorMsg:
		m.saving = false
		m.err = msg.err.Error()
		m.form = buildStatusForm(m.order)
		return m, m.form.Init()

	case tea.KeyPressMsg:
		if msg.String() == "esc" && !m.saving {
			return m, goTo(screenOrders)
		}
	}
	if m.saving {
		return m, nil
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}

	status := m.form.GetString("status")
	reason := m.form.GetString("reason")
	ref := m.order.Ref
	m.saving = true
	m.err = ""
	return m, orderActionCmd("Commande "+ref+" : "+format.OrderStatus(status),
		func() error { return m.api.SetOrderStatus(ref, status, reason) })
}

func (m statusFormModel) view() string {
	s := "Commande " + m.order.Ref + " de " + m.order.UserEmail +
		" (actuellement : " + format.OrderStatus(m.order.Status) + ")\n\n"
	if m.saving {
		return s + "Enregistrement…\n"
	}
	s += m.form.View()
	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err)
	}
	return s + "\n" + style.Help.Render("entrée : valider • esc : annuler")
}
