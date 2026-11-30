package admin

import (
	"fmt"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/style"
)

// ---------------------------------------------------------------------------
// Chargement des produits (en arrière-plan)
// ---------------------------------------------------------------------------

type productsLoadedMsg struct{ products []models.Product }
type productsErrorMsg struct{ err error }

func loadProductsCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		products, err := api.SearchProducts(apiclient.ProductSearch{})
		if err != nil {
			return productsErrorMsg{err}
		}
		return productsLoadedMsg{products}
	}
}

// ---------------------------------------------------------------------------
// Écran "Produits" : une table bubbles
// ---------------------------------------------------------------------------

type productsModel struct {
	api     *apiclient.Client
	table   table.Model
	loading bool
	err     string
}

func newProducts(api *apiclient.Client) (productsModel, tea.Cmd) {
	columns := []table.Column{
		{Title: "Réf", Width: 10},
		{Title: "Nom", Width: 21},
		{Title: "Catégorie", Width: 12},
		{Title: "Prix HT", Width: 10},
		{Title: "TVA", Width: 5},
		{Title: "Prix TTC", Width: 10},
	}
	// La largeur doit être donnée explicitement : sans elle (largeur 0),
	// bubbles affiche l'en-tête mais coupe toutes les lignes.
	// Chaque cellule a 1 espace de marge à gauche et à droite, d'où le +2.
	width := 0
	for _, c := range columns {
		width += c.Width + 2
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithWidth(width),  // 80 : tient dans un terminal standard
		table.WithFocused(true), // la table reçoit les flèches haut/bas
		table.WithHeight(12),
	)
	return productsModel{api: api, table: t, loading: true}, loadProductsCmd(api)
}

func (m productsModel) update(msg tea.Msg) (productsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case productsLoadedMsg:
		m.loading = false
		m.err = ""
		rows := make([]table.Row, 0, len(msg.products))
		for _, p := range msg.products {
			rows = append(rows, table.Row{
				p.Ref, p.Name, p.Category,
				euros(p.PriceHT), fmt.Sprintf("%d %%", p.VATRate), euros(p.PriceTTC),
			})
		}
		m.table.SetRows(rows)
		return m, nil

	case productsErrorMsg:
		m.loading = false
		m.err = msg.err.Error()
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "n":
			return m, goTo(screenNewProduct)
		case "r":
			m.loading = true
			return m, loadProductsCmd(m.api)
		case "esc", "q":
			return m, goTo(screenMenu)
		}
	}

	// Le reste (flèches...) va à la table
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m productsModel) view() string {
	s := "Produits\n\n"
	switch {
	case m.loading:
		s += "Chargement…\n"
	case m.err != "":
		s += style.Error.Render("✗ "+m.err) + "\n"
	default:
		s += m.table.View() + "\n"
		s += fmt.Sprintf("%d produit(s)\n", len(m.table.Rows()))
	}
	return s + "\n" + style.Help.Render("↑/↓ : naviguer • n : nouveau produit • r : rafraîchir • esc : menu")
}

// euros formate des centimes : 4410 -> "44,10 €"
func euros(cents int64) string {
	return fmt.Sprintf("%d,%02d €", cents/100, cents%100)
}
