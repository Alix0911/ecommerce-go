package client

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/tui/style"
)

// Écran "Mot de passe oublié", en 2 étapes (sans être connecté) :
//   1. email                                   -> POST /api/password/forgot
//   2. email + code + nouveau mot de passe     -> POST /api/password/reset
// Puis retour à l'écran de connexion avec l'email pré-rempli.

type forgotStep int

const (
	stepEmail forgotStep = iota
	stepReset
)

type forgotModel struct {
	api     *apiclient.Client
	step    forgotStep
	form    *huh.Form
	email   string
	loading bool
	info    string
	err     string
}

func newForgot(api *apiclient.Client) (forgotModel, tea.Cmd) {
	m := forgotModel{api: api, step: stepEmail, form: emailForm("")}
	return m, m.form.Init()
}

func emailForm(email string) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("email").Title("Email du compte").
				Value(&email).Validate(validEmail),
		),
	).WithShowHelp(false)
}

func resetForm(email string) *huh.Form {
	var pw string // lié au nouveau mot de passe, lu par la validation de la confirmation
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("email").Title("Email").
				Value(&email).Validate(validEmail),
			huh.NewInput().Key("code").Title("Code reçu").Placeholder("6 chiffres").
				Validate(validCode),
			huh.NewInput().Key("password").Title("Nouveau mot de passe (8 caractères minimum)").
				EchoMode(huh.EchoModePassword).Value(&pw).Validate(validPassword),
			huh.NewInput().Key("confirm").Title("Confirmer le mot de passe").
				EchoMode(huh.EchoModePassword).Validate(sameAs(&pw)),
		),
	).WithShowHelp(false)
}

func (m forgotModel) update(msg tea.Msg) (forgotModel, tea.Cmd) {
	switch msg := msg.(type) {

	case actionDoneMsg:
		m.loading = false
		if m.step == stepEmail {
			// L'API répond OK même si l'email n'existe pas : on reste vague exprès.
			m.step = stepReset
			m.info = "Si ce compte existe, un code a été envoyé. " + codeHint
			m.form = resetForm(m.email)
			return m, m.form.Init()
		}
		return m, toLogin(m.email, "Mot de passe modifié, vous pouvez vous connecter.")

	case actionErrorMsg:
		// ex. "code invalide"
		m.loading = false
		m.err = msg.err.Error()
		if m.step == stepEmail {
			m.form = emailForm(m.email)
		} else {
			m.form = resetForm(m.email)
		}
		return m, m.form.Init()

	case tea.KeyPressMsg:
		if msg.String() == "esc" && !m.loading {
			return m, goTo(screenWelcome)
		}
	}

	if m.loading {
		return m, nil
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}

	m.loading = true
	m.err = ""
	m.email = strings.ToLower(strings.TrimSpace(m.form.GetString("email")))
	email := m.email
	if m.step == stepEmail {
		return m, actionCmd(func() error { return m.api.ForgotPassword(email) })
	}
	code := strings.TrimSpace(m.form.GetString("code"))
	password := m.form.GetString("password")
	return m, actionCmd(func() error { return m.api.ResetPassword(email, code, password) })
}

func (m forgotModel) view() string {
	s := style.Title.Render("Mot de passe oublié") + "\n"
	if m.info != "" {
		s += style.Success.Render("✓ "+m.info) + "\n\n"
	}
	if m.loading {
		s += "Envoi…\n"
	} else {
		s += m.form.View()
	}
	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err)
	}
	return s + "\n" + style.Help.Render("entrée : champ suivant / valider • esc : retour")
}
