package client

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/tui/style"
)

// welcomeModel : le premier écran, avant d'être connecté.
type welcomeModel struct {
	form *huh.Form
}

func newWelcome() (welcomeModel, tea.Cmd) {
	m := welcomeModel{form: huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Key("choice").
				Title("Bienvenue !").
				Options(
					huh.NewOption("Se connecter", "login"),
					huh.NewOption("Créer un compte", "register"),
					huh.NewOption("Confirmer mon compte (j'ai reçu un code)", "confirm"),
					huh.NewOption("Mot de passe oublié", "forgot"),
					huh.NewOption("Quitter", "quit"),
				),
		),
	).WithShowHelp(false)}
	return m, m.form.Init()
}

func (m welcomeModel) update(msg tea.Msg) (welcomeModel, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}

	switch m.form.GetString("choice") {
	case "login":
		return m, goTo(screenLogin)
	case "register":
		return m, goTo(screenRegister)
	case "confirm":
		return m, goTo(screenConfirm)
	case "forgot":
		return m, goTo(screenForgot)
	default:
		return m, tea.Quit
	}
}

func (m welcomeModel) view() string {
	return style.Title.Render("🛒 Shop") + "\n" + m.form.View() + "\n" +
		style.Help.Render("↑/↓ : choisir • entrée : valider • ctrl+c : quitter")
}
