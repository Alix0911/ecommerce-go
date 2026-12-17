package admin

import (
	"errors"
	"net/mail"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/style"
)

type openUserFormMsg struct{ user *models.User }

func openUserForm(u *models.User) tea.Cmd {
	return func() tea.Msg { return openUserFormMsg{u} }
}


type userFormModel struct {
	api    *apiclient.Client
	id     int64 // 0 = création
	input  apiclient.UserInput
	form   *huh.Form
	saving bool
	err    string
}

func newUserForm(api *apiclient.Client, u *models.User) (userFormModel, tea.Cmd) {
	m := userFormModel{api: api, input: apiclient.UserInput{Role: "client"}}
	if u != nil {
		m.id = u.ID
		m.input = apiclient.UserInput{Email: u.Email, Role: u.Role}
	}
	m.form = buildUserForm(m.input, m.id == 0)
	return m, m.form.Init()
}

func buildUserForm(in apiclient.UserInput, creating bool) *huh.Form {
	passwordTitle := "Nouveau mot de passe (vide = inchangé)"
	if creating {
		passwordTitle = "Mot de passe (8 caractères minimum)"
	}
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("email").Title("Email").
				Value(&in.Email).Validate(validEmail),
			huh.NewInput().Key("password").Title(passwordTitle).
				EchoMode(huh.EchoModePassword).
				Validate(func(s string) error {
					if s == "" && !creating {
						return nil
					}
					if len(s) < 8 {
						return errors.New("le mot de passe doit faire au moins 8 caractères")
					}
					return nil
				}),
			huh.NewSelect[string]().Key("role").Title("Rôle").
				Options(huh.NewOption("Client", "client"), huh.NewOption("Admin", "admin")).
				Value(&in.Role),
		),
	).WithShowHelp(false)
}

func (m userFormModel) update(msg tea.Msg) (userFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case usersErrorMsg:
		m.saving = false
		m.err = msg.err.Error()
		m.form = buildUserForm(m.input, m.id == 0)
		return m, m.form.Init()

	case tea.KeyPressMsg:
		if msg.String() == "esc" && !m.saving {
			return m, goTo(screenUsers)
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

	m.input = apiclient.UserInput{
		Email:    strings.TrimSpace(m.form.GetString("email")),
		Password: m.form.GetString("password"),
		Role:     m.form.GetString("role"),
	}
	m.saving = true
	m.err = ""
	if m.id == 0 {
		return m, userActionCmd("Utilisateur "+m.input.Email+" créé",
			func() error { return m.api.CreateUser(m.input) })
	}
	return m, userActionCmd("Utilisateur "+m.input.Email+" modifié",
		func() error { return m.api.UpdateUser(m.id, m.input) })
}

func (m userFormModel) view() string {
	s := "Modifier l'utilisateur\n\n"
	if m.id == 0 {
		s = "Nouvel utilisateur\n\n"
	}
	if m.saving {
		return s + "Enregistrement…\n"
	}
	s += m.form.View()
	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err)
	}
	return s + "\n" + style.Help.Render("entrée : champ suivant / valider • esc : annuler")
}

func validEmail(s string) error {
	if _, err := mail.ParseAddress(strings.TrimSpace(s)); err != nil {
		return errors.New("email invalide")
	}
	return nil
}