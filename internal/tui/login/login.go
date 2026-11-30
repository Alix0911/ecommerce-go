// Package login contient l'écran de connexion, partagé par les CLI client et admin.
package login

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/style"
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

// Model est l'écran de connexion.
type Model struct {
	api     *apiclient.Client
	title   string
	form    *huh.Form
	loading bool         // true pendant l'appel HTTP
	err     string       // dernier message d'erreur
	info    string       // message de succès venant de l'extérieur
	user    *models.User // rempli quand la connexion a réussi
}

func New(api *apiclient.Client, title string) Model {
	return Model{api: api, title: title, form: newForm("")}
}

// User renvoie l'utilisateur connecté, ou nil tant que la connexion n'a pas réussi.
// Un écran parent (ex. le CLI admin) s'en sert pour savoir quand passer à la suite.
func (m Model) User() *models.User {
	return m.user
}

// WithError affiche un message d'erreur venant de l'extérieur
// (ex. "accès réservé aux administrateurs").
func (m Model) WithError(msg string) Model {
	m.err = msg
	return m
}

// WithInfo affiche un message de succès venant de l'extérieur
// (ex. "compte confirmé, vous pouvez vous connecter").
func (m Model) WithInfo(msg string) Model {
	m.info = msg
	return m
}

// WithEmail pré-remplit le champ email (ex. juste après l'inscription).
func (m Model) WithEmail(email string) Model {
	m.form = newForm(email)
	return m
}

// newForm crée le formulaire huh. Un formulaire huh terminé ne peut pas
// être réutilisé : après une erreur on en recrée un (en gardant l'email tapé).
//
// On lit les valeurs avec form.GetString("email") plutôt qu'avec .Value(&m.email) :
// le model est copié à chaque Update (récepteur par valeur), un pointeur vers
// un de ses champs pointerait vers une ancienne copie.
func newForm(email string) *huh.Form {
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
func (m Model) Init() tea.Cmd {
	return m.form.Init()
}

// Update reçoit TOUS les événements : touches, réponses HTTP, redimensionnement...
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		m.form = newForm(m.form.GetString("email"))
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
		m.info = ""
		email := m.form.GetString("email")
		password := m.form.GetString("password")
		return m, tea.Batch(cmd, loginCmd(m.api, email, password))
	}

	return m, cmd
}

// View transforme l'état en texte. Elle est appelée après chaque Update.
func (m Model) View() tea.View {
	s := style.Title.Render(m.title) + "\n"

	switch {
	case m.user != nil:
		s += style.Success.Render("Connecté en tant que "+m.user.Email) + "\n\n"
		s += style.Help.Render("q : quitter")

	case m.loading:
		s += "Connexion en cours…"

	default:
		if m.info != "" {
			s += style.Success.Render("✓ "+m.info) + "\n\n"
		}
		s += m.form.View()
		if m.err != "" {
			s += "\n" + style.Error.Render("✗ "+m.err)
		}
		s += "\n" + style.Help.Render("ctrl+c : quitter")
	}

	return tea.NewView(s + "\n")
}
