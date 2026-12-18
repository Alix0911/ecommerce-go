package admin

import (
	"fmt"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/format"
	"shop/internal/tui/style"
)

// Écran "Commandes" : toutes les commandes, le détail de la sélectionnée,
// s pour changer son statut, n pour créer une commande, x pour la supprimer.

type ordersLoadedMsg struct{ orders []models.Order }
type ordersErrorMsg struct{ err error }
type orderDoneMsg struct{ info string } // création, changement de statut ou suppression réussi

func loadOrdersCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		orders, err := api.ListOrders()
		if err != nil {
			return ordersErrorMsg{err}
		}
		return ordersLoadedMsg{orders}
	}
}

type ordersModel struct {
	api      *apiclient.Client
	table    table.Model
	orders   []models.Order
	loading  bool
	deleting bool // confirmation de suppression affichée
	err      string
}

func newOrders(api *apiclient.Client) (ordersModel, tea.Cmd) {
	columns := []table.Column{
		{Title: "Réf", Width: 10},
		{Title: "Client", Width: 20},
		{Title: "Date", Width: 16},
		{Title: "Statut", Width: 21},
		{Title: "Total TTC", Width: 11},
	}
	width := 0
	for _, c := range columns {
		width += c.Width + 2
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithWidth(width),
		table.WithFocused(true),
		table.WithHeight(10),
	)
	return ordersModel{api: api, table: t, loading: true}, loadOrdersCmd(api)
}

func (m ordersModel) update(msg tea.Msg) (ordersModel, tea.Cmd) {
	switch msg := msg.(type) {
	case ordersLoadedMsg:
		m.loading = false
		m.err = ""
		m.orders = msg.orders
		rows := make([]table.Row, 0, len(msg.orders))
		for _, o := range msg.orders {
			rows = append(rows, table.Row{
				o.Ref, o.UserEmail, format.Date(o), format.OrderStatus(o.Status), format.Euros(o.TotalTTC),
			})
		}
		m.table.SetRows(rows)
		return m, nil

	case ordersErrorMsg:
		m.loading = false
		m.err = msg.err.Error()
		return m, nil

	case tea.KeyPressMsg:
		m.err = "" // un message d'erreur disparaît à la touche suivante
		if m.deleting {
			m.deleting = false
			if msg.String() != "o" {
				return m, nil
			}
			ref := m.orders[m.table.Cursor()].Ref
			return m, orderActionCmd("Commande "+ref+" supprimée", func() error { return m.api.DeleteOrder(ref) })
		}

		switch msg.String() {
		case "n":
			return m, goTo(screenOrderForm)
		case "r":
			m.loading = true
			return m, loadOrdersCmd(m.api)
		case "esc", "q":
			return m, goTo(screenMenu)
		case "s", "enter":
			if !m.loading && len(m.orders) > 0 {
				o := m.orders[m.table.Cursor()]
				if o.Refunded {
					m.err = "commande remboursée : son statut ne peut plus changer"
					return m, nil
				}
				return m, func() tea.Msg { return openStatusFormMsg{o} }
			}
		case "x":
			if !m.loading && len(m.orders) > 0 {
				m.err = ""
				m.deleting = true
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m ordersModel) view() string {
	s := "Commandes\n\n"
	switch {
	case m.loading:
		s += "Chargement…\n"
	case len(m.orders) == 0:
		if m.err == "" {
			s += "Aucune commande.\n"
		}
	default:
		s += m.table.View() + "\n"
		s += fmt.Sprintf("%d commande(s)\n\n", len(m.orders))
		s += format.OrderDetail(m.orders[m.table.Cursor()])
	}
	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err) + "\n"
	}
	if m.deleting {
		return s + "\n" + style.Error.Render(deleteWarning(m.orders[m.table.Cursor()])) + "\n" +
			style.Help.Render("o : oui • autre touche : non")
	}
	return s + "\n" + style.Help.Render("↑/↓ : choisir • s : statut • n : nouvelle • x : supprimer • r : rafraîchir • esc : menu")
}

// deleteWarning : la question de confirmation, qui prévient du remboursement automatique.
func deleteWarning(o models.Order) string {
	q := "Supprimer " + o.Ref + " ?"
	if o.CardLast4 != "" && !o.Refunded {
		q += "\nSon paiement de " + format.Euros(o.TotalTTC) + " ne sera plus lié à aucune commande :" +
			"\nil sera remboursé automatiquement après REFUND_AFTER (24 h par défaut)."
	}
	return q
}
