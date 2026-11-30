package client

import (
	"errors"
	"net/mail"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// Ce fichier regroupe ce qui est commun aux écrans "Créer un compte" et
// "Mot de passe oublié" : la commande pour appeler l'API en arrière-plan,
// et les validations des champs.

// ---------------------------------------------------------------------------
// Appel API en arrière-plan qui ne renvoie rien d'autre qu'une erreur
// (Register, Confirm, ForgotPassword, ResetPassword)
// ---------------------------------------------------------------------------

type actionDoneMsg struct{}
type actionErrorMsg struct{ err error }

func actionCmd(op func() error) tea.Cmd {
	return func() tea.Msg {
		if err := op(); err != nil {
			return actionErrorMsg{err}
		}
		return actionDoneMsg{}
	}
}

// toLoginMsg : aller à l'écran de connexion avec l'email pré-rempli
// et un message de succès.
type toLoginMsg struct {
	email string
	info  string
}

func toLogin(email, info string) tea.Cmd {
	return func() tea.Msg { return toLoginMsg{email, info} }
}

// codeHint : rappelle où trouver le code, puisque les emails ne sont pas
// vraiment envoyés dans ce projet (le serveur écrit le code dans ses logs).
const codeHint = "Le code a été envoyé par email (en démo : voir les logs du serveur, ex. docker compose logs api)."

// ---------------------------------------------------------------------------
// Validations (les mêmes règles que le serveur, pour prévenir l'utilisateur
// avant même d'envoyer la requête ; le serveur revérifie de toute façon)
// ---------------------------------------------------------------------------

func validEmail(s string) error {
	if _, err := mail.ParseAddress(strings.TrimSpace(s)); err != nil {
		return errors.New("email invalide")
	}
	return nil
}

func validPassword(s string) error {
	if len(s) < 8 {
		return errors.New("le mot de passe doit faire au moins 8 caractères")
	}
	return nil
}

// validCode : 6 chiffres (codes générés par ids.Code côté serveur).
func validCode(s string) error {
	s = strings.TrimSpace(s)
	if len(s) != 6 || strings.Trim(s, "0123456789") != "" {
		return errors.New("le code fait 6 chiffres")
	}
	return nil
}

// sameAs renvoie une validation qui vérifie que la saisie est égale à *other.
// other pointe vers une variable locale liée au champ "mot de passe" avec .Value(&pw) :
// ce n'est PAS un champ du model (qui est copié à chaque Update), donc le pointeur
// reste valable et contient toujours ce que l'utilisateur a tapé.
func sameAs(other *string) func(string) error {
	return func(s string) error {
		if s != *other {
			return errors.New("les mots de passe ne correspondent pas")
		}
		return nil
	}
}
