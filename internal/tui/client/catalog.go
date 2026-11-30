package client

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/format"
	"shop/internal/tui/style"
)

// ---------------------------------------------------------------------------
// Commandes en arrière-plan : recherche et ajout au panier
// ---------------------------------------------------------------------------

type productsLoadedMsg struct{ products []models.Product }
type addedToBasketMsg struct {
	name   string
	basket *models.Basket
}
type catalogErrorMsg struct{ err error }

func searchCmd(api *apiclient.Client, s apiclient.ProductSearch) tea.Cmd {
	return func() tea.Msg {
		products, err := api.SearchProducts(s)
		if err != nil {
			return catalogErrorMsg{err}
		}
		return productsLoadedMsg{products}
	}
}

func addToBasketCmd(api *apiclient.Client, p models.Product) tea.Cmd {
	return func() tea.Msg {
		b, err := api.AddToBasket(p.Ref, 1)
		if err != nil {
			return catalogErrorMsg{err}
		}
		return addedToBasketMsg{p.Name, b}
	}
}

// ---------------------------------------------------------------------------
// Filtres de recherche (formulaire huh)
// ---------------------------------------------------------------------------

// searchInput : les filtres tels que tapés (en texte), pour pré-remplir
// le formulaire la fois suivante.
type searchInput struct {
	Query, Category string
	PriceType       string // "ttc" ou "ht"
	Min, Max        string // en euros, vides = pas de borne
}

func newSearchForm(in searchInput) *huh.Form {
	validPrice := func(s string) error { _, err := format.OptionalEuros(s); return err }
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("query").Title("Nom ou description").Value(&in.Query),
			huh.NewInput().Key("category").Title("Catégorie").Value(&in.Category),
			huh.NewSelect[string]().Key("priceType").Title("Filtrer le prix").
				Options(huh.NewOption("TTC", "ttc"), huh.NewOption("HT", "ht")).
				Value(&in.PriceType),
			huh.NewInput().Key("min").Title("Prix minimum (€)").Placeholder("vide = pas de minimum").
				Value(&in.Min).Validate(validPrice),
			huh.NewInput().Key("max").Title("Prix maximum (€)").Placeholder("vide = pas de maximum").
				Value(&in.Max).Validate(validPrice),
		),
	).WithShowHelp(false)
}

// toSearch convertit la saisie en critères pour l'API.
// Les prix ont déjà été validés par le formulaire.
func (in searchInput) toSearch() apiclient.ProductSearch {
	s := apiclient.ProductSearch{
		Query:    strings.TrimSpace(in.Query),
		Category: strings.TrimSpace(in.Category),
	}
	minPrice, _ := format.OptionalEuros(in.Min)
	maxPrice, _ := format.OptionalEuros(in.Max)
	if in.PriceType == "ht" {
		s.MinHT, s.MaxHT = minPrice, maxPrice
	} else {
		s.MinTTC, s.MaxTTC = minPrice, maxPrice
	}
	return s
}

// describe résume les filtres actifs pour l'affichage.
func (in searchInput) describe() string {
	var parts []string
	if q := strings.TrimSpace(in.Query); q != "" {
		parts = append(parts, fmt.Sprintf("« %s »", q))
	}
	if c := strings.TrimSpace(in.Category); c != "" {
		parts = append(parts, "catégorie "+c)
	}
	label := strings.ToUpper(in.PriceType)
	if v, _ := format.OptionalEuros(in.Min); v != nil {
		parts = append(parts, fmt.Sprintf("%s ≥ %s", label, format.Euros(*v)))
	}
	if v, _ := format.OptionalEuros(in.Max); v != nil {
		parts = append(parts, fmt.Sprintf("%s ≤ %s", label, format.Euros(*v)))
	}
	if len(parts) == 0 {
		return "tous les produits"
	}
	return strings.Join(parts, ", ")
}

// ---------------------------------------------------------------------------
// Écran "Catalogue" : filtres + table des résultats
// ---------------------------------------------------------------------------

type catalogModel struct {
	api       *apiclient.Client
	table     table.Model
	products  []models.Product // même ordre que les lignes de la table
	search    searchInput
	form      *huh.Form // formulaire de filtres
	filtering bool      // true = le formulaire est affiché à la place de la table
	loading   bool
	info      string // ex. "Ajouté au panier"
	err       string
}

func newCatalog(api *apiclient.Client) (catalogModel, tea.Cmd) {
	columns := []table.Column{
		{Title: "Réf", Width: 10},
		{Title: "Nom", Width: 22},
		{Title: "Catégorie", Width: 12},
		{Title: "Prix HT", Width: 10},
		{Title: "Prix TTC", Width: 10},
	}
	// Largeur explicite obligatoire : à 0, bubbles coupe toutes les lignes.
	width := 0
	for _, c := range columns {
		width += c.Width + 2 // 1 espace de marge de chaque côté
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithWidth(width),
		table.WithFocused(true),
		table.WithHeight(12),
	)

	m := catalogModel{api: api, table: t, search: searchInput{PriceType: "ttc"}, loading: true}
	return m, searchCmd(api, m.search.toSearch())
}

func (m catalogModel) update(msg tea.Msg) (catalogModel, tea.Cmd) {
	// Réponses des commandes en arrière-plan
	switch msg := msg.(type) {
	case productsLoadedMsg:
		m.loading = false
		m.err = ""
		m.products = msg.products
		rows := make([]table.Row, 0, len(msg.products))
		for _, p := range msg.products {
			rows = append(rows, table.Row{p.Ref, p.Name, p.Category, format.Euros(p.PriceHT), format.Euros(p.PriceTTC)})
		}
		m.table.SetRows(rows)
		m.table.SetCursor(0)
		return m, nil

	case addedToBasketMsg:
		m.err = ""
		m.info = fmt.Sprintf("« %s » ajouté au panier — %d article(s), total %s",
			msg.name, countItems(msg.basket), format.Euros(msg.basket.TotalTTC))
		return m, nil

	case catalogErrorMsg:
		m.loading = false
		m.info = ""
		m.err = msg.err.Error()
		return m, nil
	}

	if m.filtering {
		return m.updateFilters(msg)
	}
	return m.updateTable(msg)
}

// updateFilters : le formulaire de filtres est affiché.
func (m catalogModel) updateFilters(msg tea.Msg) (catalogModel, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
		m.filtering = false // on annule, les anciens filtres restent
		return m, nil
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}

	// Filtres validés : on relance la recherche
	m.search = searchInput{
		Query:     m.form.GetString("query"),
		Category:  m.form.GetString("category"),
		PriceType: m.form.GetString("priceType"),
		Min:       m.form.GetString("min"),
		Max:       m.form.GetString("max"),
	}
	m.filtering = false
	m.loading = true
	m.info = ""
	return m, searchCmd(m.api, m.search.toSearch())
}

// updateTable : la liste des produits est affichée.
func (m catalogModel) updateTable(msg tea.Msg) (catalogModel, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "/":
			m.form = newSearchForm(m.search)
			m.filtering = true
			return m, m.form.Init()
		case "c":
			m.search = searchInput{PriceType: "ttc"}
			m.loading = true
			m.info = ""
			return m, searchCmd(m.api, m.search.toSearch())
		case "a", "enter":
			if len(m.products) == 0 || m.loading {
				return m, nil
			}
			p := m.products[m.table.Cursor()]
			return m, addToBasketCmd(m.api, p)
		case "p":
			return m, goTo(screenBasket)
		case "esc", "q":
			return m, goTo(screenMenu)
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m catalogModel) view() string {
	if m.filtering {
		return "Rechercher des produits\n\n" + m.form.View() + "\n" +
			style.Help.Render("entrée : champ suivant / rechercher • esc : annuler")
	}

	s := "Catalogue — " + m.search.describe() + "\n\n"
	switch {
	case m.loading:
		s += "Chargement…\n"
	case len(m.products) == 0:
		s += "Aucun produit ne correspond à la recherche.\n"
	default:
		s += m.table.View() + "\n"
		s += fmt.Sprintf("%d produit(s)\n", len(m.products))
	}

	if m.info != "" {
		s += style.Success.Render("✓ "+m.info) + "\n"
	}
	if m.err != "" {
		s += style.Error.Render("✗ "+m.err) + "\n"
	}
	return s + "\n" + style.Help.Render("/ : rechercher • c : effacer les filtres • a/entrée : ajouter au panier • p : panier • esc : menu")
}

// countItems compte le nombre total d'articles (somme des quantités).
func countItems(b *models.Basket) int64 {
	var n int64
	for _, it := range b.Items {
		n += it.Quantity
	}
	return n
}
