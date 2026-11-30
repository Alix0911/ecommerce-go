// Package client contient l'interface Bubble Tea du CLI client.
//
// Même organisation que le CLI admin (internal/tui/admin) : un model RACINE (App)
// qui sait quel écran est affiché, et un model par écran.
// Pour changer d'écran, un écran renvoie la commande goTo(...).
package client

import (
	tea "charm.land/bubbletea/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/login"
	"shop/internal/tui/style"
)

type screen int

const (
	screenLogin screen = iota
	screenMenu
	screenCatalog
	screenBasket
)

// ---------------------------------------------------------------------------
// Navigation
// ---------------------------------------------------------------------------

type goToMsg struct{ to screen }
type logoutMsg struct{}

func goTo(s screen) tea.Cmd {
	return func() tea.Msg { return goToMsg{s} }
}

func logoutCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		api.Logout()
		return nil
	}
}

// ---------------------------------------------------------------------------
// App : le model racine
// ---------------------------------------------------------------------------

const loginTitle = "🛒 Shop — Connexion"

type App struct {
	api    *apiclient.Client
	user   *models.User
	screen screen

	login   login.Model
	menu    menuModel
	catalog catalogModel
	basket  basketModel
}

func New(api *apiclient.Client) App {
	return App{api: api, screen: screenLogin, login: login.New(api, loginTitle)}
}

func (a App) Init() tea.Cmd {
	return a.login.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
	case goToMsg:
		return a.open(msg.to)
	case logoutMsg:
		a.user = nil
		a.login = login.New(a.api, loginTitle)
		a.screen = screenLogin
		return a, tea.Batch(logoutCmd(a.api), a.login.Init())
	}

	var cmd tea.Cmd
	switch a.screen {
	case screenLogin:
		return a.updateLogin(msg)
	case screenMenu:
		a.menu, cmd = a.menu.update(msg)
	case screenCatalog:
		a.catalog, cmd = a.catalog.update(msg)
	case screenBasket:
		a.basket, cmd = a.basket.update(msg)
	}
	return a, cmd
}

// updateLogin transmet le message à l'écran de connexion et passe au menu
// dès que la connexion a réussi.
func (a App) updateLogin(msg tea.Msg) (tea.Model, tea.Cmd) {
	m, cmd := a.login.Update(msg)
	a.login = m.(login.Model)

	if user := a.login.User(); user != nil {
		a.user = user
		return a.open(screenMenu)
	}
	return a, cmd
}

// open crée l'écran demandé (à neuf) et renvoie sa commande de démarrage.
func (a App) open(s screen) (App, tea.Cmd) {
	a.screen = s
	var cmd tea.Cmd
	switch s {
	case screenMenu:
		a.menu, cmd = newMenu()
	case screenCatalog:
		a.catalog, cmd = newCatalog(a.api)
	case screenBasket:
		a.basket, cmd = newBasket(a.api)
	}
	return a, cmd
}

func (a App) View() tea.View {
	if a.screen == screenLogin {
		return a.login.View()
	}

	s := style.Title.Render("🛒 Shop") + "  " + style.Help.Render(a.user.Email) + "\n"
	switch a.screen {
	case screenMenu:
		s += a.menu.view()
	case screenCatalog:
		s += a.catalog.view()
	case screenBasket:
		s += a.basket.view()
	}
	return tea.NewView(s + "\n")
}
