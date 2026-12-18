package client

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/tui/style"
)

// menuModel : le menu principal, un simple huh.Select.
type menuModel struct {
	form *huh.Form
}

func newMenu() (menuModel, tea.Cmd) {
	m := menuModel{form: huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Key("choice").
				Title("Que voulez-vous faire ?").
				Options(
					huh.NewOption("Rechercher des produits", "catalog"),
					huh.NewOption("Mon panier", "basket"),
					huh.NewOption("Mes commandes", "orders"),
					huh.NewOption("Se déconnecter", "logout"),
					huh.NewOption("Quitter", "quit"),
				),
		),
	).WithShowHelp(false)}
	return m, m.form.Init()
}

func (m menuModel) update(msg tea.Msg) (menuModel, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}

	switch m.form.GetString("choice") {
	case "catalog":
		return m, goTo(screenCatalog)
	case "basket":
		return m, goTo(screenBasket)
	case "orders":
		return m, goTo(screenOrders)
	case "logout":
		return m, func() tea.Msg { return logoutMsg{} }
	default:
		return m, tea.Quit
	}
}

func (m menuModel) view() string {
	return m.form.View() + "\n" + style.Help.Render("↑/↓ : choisir • entrée : valider • ctrl+c : quitter")
}
