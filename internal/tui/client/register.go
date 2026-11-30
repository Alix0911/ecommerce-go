package client

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/tui/style"
)

// Écran "Créer un compte", en 2 étapes :
//   1. email + mot de passe  -> POST /api/register (le serveur envoie un code)
//   2. email + code          -> POST /api/confirm
// Puis retour à l'écran de connexion avec l'email pré-rempli.
//
// L'étape 2 est aussi accessible directement depuis l'accueil
// ("Confirmer mon compte"), si on a quitté avant d'entrer le code.

type registerStep int

const (
	stepAccount registerStep = iota
	stepCode
)

type registerModel struct {
	api     *apiclient.Client
	step    registerStep
	form    *huh.Form
	email   string
	loading bool
	info    string
	err     string
}

// newRegister : atCode = true pour commencer directement à l'étape du code.
func newRegister(api *apiclient.Client, atCode bool) (registerModel, tea.Cmd) {
	m := registerModel{api: api, step: stepAccount, form: accountForm("")}
	if atCode {
		m.step = stepCode
		m.form = codeForm("")
	}
	return m, m.form.Init()
}

func accountForm(email string) *huh.Form {
	var pw string // lié au champ mot de passe, lu par la validation de la confirmation
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("email").Title("Email").
				Value(&email).Validate(validEmail),
			huh.NewInput().Key("password").Title("Mot de passe (8 caractères minimum)").
				EchoMode(huh.EchoModePassword).Value(&pw).Validate(validPassword),
			huh.NewInput().Key("confirm").Title("Confirmer le mot de passe").
				EchoMode(huh.EchoModePassword).Validate(sameAs(&pw)),
		),
	).WithShowHelp(false)
}

func codeForm(email string) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("email").Title("Email").
				Value(&email).Validate(validEmail),
			huh.NewInput().Key("code").Title("Code de confirmation").Placeholder("6 chiffres").
				Validate(validCode),
		),
	).WithShowHelp(false)
}

func (m registerModel) update(msg tea.Msg) (registerModel, tea.Cmd) {
	switch msg := msg.(type) {

	case actionDoneMsg:
		m.loading = false
		if m.step == stepAccount {
			// Compte créé : on passe à la saisie du code
			m.step = stepCode
			m.info = "Compte créé ! " + codeHint
			m.form = codeForm(m.email)
			return m, m.form.Init()
		}
		// Code accepté : direction l'écran de connexion
		return m, toLogin(m.email, "Compte confirmé, vous pouvez vous connecter.")

	case actionErrorMsg:
		// ex. "cet email est déjà utilisé", "code invalide ou compte déjà confirmé"
		m.loading = false
		m.err = msg.err.Error()
		if m.step == stepAccount {
			m.form = accountForm(m.email)
		} else {
			m.form = codeForm(m.email)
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

	// Formulaire validé : appel à l'API en arrière-plan
	m.loading = true
	m.err = ""
	m.email = strings.ToLower(strings.TrimSpace(m.form.GetString("email")))
	email := m.email
	if m.step == stepAccount {
		password := m.form.GetString("password")
		return m, actionCmd(func() error { return m.api.Register(email, password) })
	}
	code := strings.TrimSpace(m.form.GetString("code"))
	return m, actionCmd(func() error { return m.api.Confirm(email, code) })
}

func (m registerModel) view() string {
	title := "Créer un compte"
	if m.step == stepCode {
		title = "Confirmer mon compte"
	}
	s := style.Title.Render(title) + "\n"

	if m.info != "" {
		s += style.Success.Render("✓ "+m.info) + "\n\n"
	} else if m.step == stepCode {
		s += style.Help.Render(codeHint) + "\n\n"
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
