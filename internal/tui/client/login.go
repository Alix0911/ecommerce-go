// Package client contient les écrans Bubble Tea du CLI client.
package client

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
)

// ---------------------------------------------------------------------------
// Styles (lipgloss)
// ---------------------------------------------------------------------------

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212")).MarginBottom(1)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

// ---------------------------------------------------------------------------
// Messages : ce que la commande HTTP renvoie à Update quand elle a fini
// ---------------------------------------------------------------------------

type loginSuccessMsg struct{ user *models.User }
type loginErrorMsg struct{ err error }

// loginCmd fait l'appel HTTP EN ARRIÈRE-PLAN.
// Une tea.Cmd est juste une fonction : Bubble Tea l'exécute dans une goroutine,
// puis envoie le message qu'elle retourne à Update. Pendant ce temps,
// l'interface continue de s'afficher et de répondre.
func loginCmd(api *apiclient.Client, email, password string) tea.Cmd {
	return func() tea.Msg {
		user, err := api.Login(email, password)
		if err != nil {
			return loginErrorMsg{err}
		}
		return loginSuccessMsg{user}
	}
}

// ---------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------

// LoginModel est l'écran de connexion.
type LoginModel struct {
	api     *apiclient.Client
	form    *huh.Form
	loading bool         // true pendant l'appel HTTP
	err     string       // dernier message d'erreur de l'API
	user    *models.User // rempli quand la connexion a réussi
}

func NewLoginModel(api *apiclient.Client) LoginModel {
	return LoginModel{api: api, form: newLoginForm("")}
}

// newLoginForm crée le formulaire huh. Un formulaire huh terminé ne peut pas
// être réutilisé : après une erreur on en recrée un (en gardant l'email tapé).
//
// On lit les valeurs avec form.GetString("email") plutôt qu'avec .Value(&m.email) :
// le model est copié à chaque Update (récepteur par valeur), un pointeur vers
// un de ses champs pointerait vers une ancienne copie.
func newLoginForm(email string) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Key("email").
				Title("Email").
				Value(&email). // valeur initiale seulement
				Validate(notEmpty("l'email est obligatoire")),
			huh.NewInput().
				Key("password").
				Title("Mot de passe").
				EchoMode(huh.EchoModePassword). // affiche des ••• au lieu du texte
				Validate(notEmpty("le mot de passe est obligatoire")),
		),
	)
}

func notEmpty(msg string) func(string) error {
	return func(s string) error {
		if s == "" {
			return errors.New(msg)
		}
		return nil
	}
}

// Init : la première commande à lancer. Le formulaire a besoin de la sienne
// (curseur qui clignote, focus du premier champ...).
func (m LoginModel) Init() tea.Cmd {
	return m.form.Init()
}

// Update reçoit TOUS les événements : touches, réponses HTTP, redimensionnement...
func (m LoginModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.user != nil && msg.String() == "q" {
			return m, tea.Quit
		}

	// ---- réponses de loginCmd ----
	case loginSuccessMsg:
		m.loading = false
		m.user = msg.user
		return m, nil

	case loginErrorMsg:
		m.loading = false
		m.err = msg.err.Error() // ex. "email ou mot de passe incorrect" (message de l'API)
		m.form = newLoginForm(m.form.GetString("email"))
		return m, m.form.Init()
	}

	// Pendant le chargement ou une fois connecté, le formulaire ne reçoit plus rien.
	if m.loading || m.user != nil {
		return m, nil
	}

	// Sinon on transmet le message au formulaire huh (c'est lui qui gère la saisie).
	// Update renvoie une interface : on revient au type *huh.Form.
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	// Le formulaire vient d'être validé (Entrée sur le dernier champ) :
	// on lance l'appel HTTP en arrière-plan.
	if m.form.State == huh.StateCompleted {
		m.loading = true
		m.err = ""
		email := m.form.GetString("email")
		password := m.form.GetString("password")
		return m, tea.Batch(cmd, loginCmd(m.api, email, password))
	}

	return m, cmd
}

// View transforme l'état en texte. Elle est appelée après chaque Update.
func (m LoginModel) View() tea.View {
	s := titleStyle.Render("🛒 Shop — Connexion") + "\n"

	switch {
	case m.user != nil:
		s += successStyle.Render("Connecté en tant que "+m.user.Email) + "\n\n"
		s += helpStyle.Render("q : quitter")

	case m.loading:
		s += "Connexion en cours…"

	default:
		s += m.form.View()
		if m.err != "" {
			s += "\n" + errorStyle.Render("✗ "+m.err)
		}
		s += "\n" + helpStyle.Render("ctrl+c : quitter")
	}

	return tea.NewView(s + "\n")
}
