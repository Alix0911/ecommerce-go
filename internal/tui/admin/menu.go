package admin

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/tui/style"
)

type logoutMsg struct{}

// menuModel : le menu principal, un simple huh.Select.
type menuModel struct {
	form *huh.Form
	info string // ex. "pas encore disponible"
}

func newMenu() (menuModel, tea.Cmd) {
	m := menuModel{form: newMenuForm()}
	return m, m.form.Init()
}

func newMenuForm() *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Key("choice").
				Title("Que voulez-vous faire ?").
				Options(
					huh.NewOption("Produits", "products"),
					huh.NewOption("Commandes (à venir)", "orders"),
					huh.NewOption("Utilisateurs", "users"),
					huh.NewOption("Se déconnecter", "logout"),
					huh.NewOption("Quitter", "quit"),
				),
		),
	).WithShowHelp(false)
}

func (m menuModel) update(msg tea.Msg) (menuModel, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}

	// Un choix a été fait
	switch m.form.GetString("choice") {
	case "products":
		return m, goTo(screenProducts)
	case "users":
		return m, goTo(screenUsers)
	case "logout":
		return m, func() tea.Msg { return logoutMsg{} }
	case "quit":
		return m, tea.Quit
	default:
		// Commandes : les routes n'existent pas encore côté API
		m.info = "Pas encore disponible : les routes admin des commandes n'existent pas encore dans l'API."
		m.form = newMenuForm()
		return m, m.form.Init()
	}
}

func (m menuModel) view() string {
	s := m.form.View()
	if m.info != "" {
		s += "\n" + style.Help.Render(m.info)
	}
	return s + "\n" + style.Help.Render("↑/↓ : choisir • entrée : valider • ctrl+c : quitter")
}
