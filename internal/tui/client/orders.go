package client

import (
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/format"
	"shop/internal/tui/style"
)

// Écran "Mes commandes" : la liste en table, et le détail de la commande sélectionnée.

type ordersMsg struct{ orders []models.Order }
type ordersErrorMsg struct{ err error }

func loadOrdersCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		orders, err := api.MyOrders()
		if err != nil {
			return ordersErrorMsg{err}
		}
		return ordersMsg{orders}
	}
}

type ordersModel struct {
	api     *apiclient.Client
	table   table.Model
	orders  []models.Order
	loading bool
	err     string
}

func newOrders(api *apiclient.Client) (ordersModel, tea.Cmd) {
	columns := []table.Column{
		{Title: "Réf", Width: 10},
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
		table.WithHeight(8),
	)
	return ordersModel{api: api, table: t, loading: true}, loadOrdersCmd(api)
}

func (m ordersModel) update(msg tea.Msg) (ordersModel, tea.Cmd) {
	switch msg := msg.(type) {
	case ordersMsg:
		m.loading = false
		m.err = ""
		m.orders = msg.orders
		rows := make([]table.Row, 0, len(msg.orders))
		for _, o := range msg.orders {
			rows = append(rows, table.Row{o.Ref, format.Date(o), format.OrderStatus(o.Status), format.Euros(o.TotalTTC)})
		}
		m.table.SetRows(rows)
		return m, nil

	case ordersErrorMsg:
		m.loading = false
		m.err = msg.err.Error()
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			return m, goTo(screenMenu)
		case "r":
			m.loading = true
			return m, loadOrdersCmd(m.api)
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m ordersModel) view() string {
	s := "Mes commandes\n\n"
	switch {
	case m.loading:
		s += "Chargement…\n"
	case m.err != "":
		s += style.Error.Render("✗ "+m.err) + "\n"
	case len(m.orders) == 0:
		s += "Aucune commande pour l'instant.\n"
	default:
		s += m.table.View() + "\n\n"
		s += format.OrderDetail(m.orders[m.table.Cursor()])
	}
	return s + "\n" + style.Help.Render("↑/↓ : choisir • r : rafraîchir • esc : menu")
}
