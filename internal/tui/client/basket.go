package client

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/format"
	"shop/internal/tui/style"
)

// ---------------------------------------------------------------------------
// Commandes en arrière-plan
// ---------------------------------------------------------------------------

// Toutes les routes du panier renvoient le panier complet : un seul message suffit.
type basketMsg struct{ basket *models.Basket }
type basketErrorMsg struct{ err error }

// basketCmd lance n'importe quelle opération sur le panier en arrière-plan.
// Ex. basketCmd(api.GetBasket) ou basketCmd(func() (...) { return api.RemoveFromBasket(ref) })
func basketCmd(op func() (*models.Basket, error)) tea.Cmd {
	return func() tea.Msg {
		b, err := op()
		if err != nil {
			return basketErrorMsg{err}
		}
		return basketMsg{b}
	}
}

// ---------------------------------------------------------------------------
// Écran "Mon panier"
// ---------------------------------------------------------------------------

var totalStyle = lipgloss.NewStyle().Bold(true)

type basketModel struct {
	api     *apiclient.Client
	table   table.Model
	basket  *models.Basket
	loading bool
	err     string
}

func newBasket(api *apiclient.Client) (basketModel, tea.Cmd) {
	columns := []table.Column{
		{Title: "Réf", Width: 10},
		{Title: "Produit", Width: 22},
		{Title: "Prix TTC", Width: 10},
		{Title: "Qté", Width: 4},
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
	return basketModel{api: api, table: t, loading: true}, basketCmd(api.GetBasket)
}

func (m basketModel) update(msg tea.Msg) (basketModel, tea.Cmd) {
	switch msg := msg.(type) {
	case basketMsg:
		m.loading = false
		m.err = ""
		m.basket = msg.basket
		rows := make([]table.Row, 0, len(msg.basket.Items))
		for _, it := range msg.basket.Items {
			rows = append(rows, table.Row{
				it.ProductRef, it.Name, format.Euros(it.UnitPriceTTC),
				strconv.FormatInt(it.Quantity, 10), format.Euros(it.LineTotalTTC),
			})
		}
		m.table.SetRows(rows)
		// Si la ligne sélectionnée a disparu (produit retiré), on remonte le curseur.
		if c := m.table.Cursor(); c >= len(rows) && len(rows) > 0 {
			m.table.SetCursor(len(rows) - 1)
		}
		return m, nil

	case basketErrorMsg:
		m.loading = false
		m.err = msg.err.Error() // ex. "la quantité doit être comprise entre 0 et 999"
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			return m, goTo(screenMenu)
		case "c":
			return m, goTo(screenCatalog)
		case "r":
			m.loading = true
			return m, basketCmd(m.api.GetBasket)
		case "p":
			if m.basket != nil && len(m.basket.Items) > 0 {
				b := m.basket
				return m, func() tea.Msg { return openPaymentMsg{b} }
			}
		}

		// Les touches suivantes agissent sur la ligne sélectionnée
		item := m.selected()
		if item == nil {
			break
		}
		ref, qty := item.ProductRef, item.Quantity
		switch msg.String() {
		case "+", "=":
			return m, basketCmd(func() (*models.Basket, error) { return m.api.SetBasketQuantity(ref, qty+1) })
		case "-":
			// à 1, passer à 0 retire le produit (comportement de l'API)
			return m, basketCmd(func() (*models.Basket, error) { return m.api.SetBasketQuantity(ref, qty-1) })
		case "d", "delete", "backspace":
			return m, basketCmd(func() (*models.Basket, error) { return m.api.RemoveFromBasket(ref) })
		case "v":
			return m, basketCmd(m.api.ClearBasket)
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// selected renvoie la ligne du panier sous le curseur (nil si panier vide).
func (m basketModel) selected() *models.BasketItem {
	if m.basket == nil || len(m.basket.Items) == 0 {
		return nil
	}
	return &m.basket.Items[m.table.Cursor()]
}

func (m basketModel) view() string {
	if m.basket == nil {
		if m.err != "" {
			return style.Error.Render("✗ "+m.err) + "\n"
		}
		return "Chargement du panier…\n"
	}

	s := fmt.Sprintf("Mon panier (%s)\n\n", m.basket.Ref)
	if len(m.basket.Items) == 0 {
		s += "Votre panier est vide. Appuyez sur c pour parcourir le catalogue.\n"
	} else {
		s += m.table.View() + "\n\n"
		s += "Livraison : " + style.Success.Render("gratuite") + "\n"
		s += totalStyle.Render("Total TTC : "+format.Euros(m.basket.TotalTTC)) + "\n"
	}

	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err) + "\n"
	}
	return s + "\n" + style.Help.Render("+/- : quantité • d : retirer • v : vider • p : payer • c : catalogue • esc : menu")
}
