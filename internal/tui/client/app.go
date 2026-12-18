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
	// avant connexion
	screenWelcome screen = iota
	screenLogin
	screenRegister
	screenConfirm // = étape "code" de l'inscription, accessible directement
	screenForgot
	// après connexion
	screenMenu
	screenCatalog
	screenBasket
	screenPayment
	screenOrders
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
	flash  string // message de succès affiché sous l'en-tête (ex. "Commande payée")

	welcome  welcomeModel
	login    login.Model
	register registerModel // sert aussi pour screenConfirm
	forgot   forgotModel
	menu     menuModel
	catalog  catalogModel
	basket   basketModel
	payment  paymentModel
	orders   ordersModel
}

func New(api *apiclient.Client) App {
	welcome, _ := newWelcome() // sa commande de démarrage est lancée par Init
	return App{api: api, screen: screenWelcome, welcome: welcome}
}

func (a App) Init() tea.Cmd {
	return a.welcome.form.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
	case goToMsg:
		a.flash = ""
		return a.open(msg.to)
	case openPaymentMsg:
		a.flash = ""
		a.screen = screenPayment
		var cmd tea.Cmd
		a.payment, cmd = newPayment(a.api, msg.basket)
		return a, cmd
	case paidMsg:
		a, cmd := a.open(screenOrders)
		a.flash = "Paiement accepté : commande " + msg.ref + " créée"
		return a, cmd
	case toLoginMsg:
		// après une inscription confirmée ou un mot de passe réinitialisé
		a.screen = screenLogin
		a.login = login.New(a.api, loginTitle).WithEmail(msg.email).WithInfo(msg.info)
		return a, a.login.Init()
	case logoutMsg:
		a.user = nil
		a, cmd := a.open(screenWelcome)
		return a, tea.Batch(logoutCmd(a.api), cmd)
	}

	var cmd tea.Cmd
	switch a.screen {
	case screenWelcome:
		a.welcome, cmd = a.welcome.update(msg)
	case screenLogin:
		if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
			return a, goTo(screenWelcome)
		}
		return a.updateLogin(msg)
	case screenRegister, screenConfirm:
		a.register, cmd = a.register.update(msg)
	case screenForgot:
		a.forgot, cmd = a.forgot.update(msg)
	case screenMenu:
		a.menu, cmd = a.menu.update(msg)
	case screenCatalog:
		a.catalog, cmd = a.catalog.update(msg)
	case screenBasket:
		a.basket, cmd = a.basket.update(msg)
	case screenPayment:
		a.payment, cmd = a.payment.update(msg)
	case screenOrders:
		a.orders, cmd = a.orders.update(msg)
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
	case screenWelcome:
		a.welcome, cmd = newWelcome()
	case screenLogin:
		a.login = login.New(a.api, loginTitle)
		cmd = a.login.Init()
	case screenRegister:
		a.register, cmd = newRegister(a.api, false)
	case screenConfirm:
		a.register, cmd = newRegister(a.api, true)
	case screenForgot:
		a.forgot, cmd = newForgot(a.api)
	case screenMenu:
		a.menu, cmd = newMenu()
	case screenCatalog:
		a.catalog, cmd = newCatalog(a.api)
	case screenBasket:
		a.basket, cmd = newBasket(a.api)
	case screenOrders:
		a.orders, cmd = newOrders(a.api)
	}
	return a, cmd
}

func (a App) View() tea.View {
	// Écrans avant connexion : pas d'en-tête avec l'email
	switch a.screen {
	case screenWelcome:
		return tea.NewView(a.welcome.view() + "\n")
	case screenLogin:
		v := a.login.View()
		v.Content += style.Help.Render("esc : retour") + "\n"
		return v
	case screenRegister, screenConfirm:
		return tea.NewView(a.register.view() + "\n")
	case screenForgot:
		return tea.NewView(a.forgot.view() + "\n")
	}

	s := style.Header("🛒 Shop", a.user.Email)
	if a.flash != "" {
		s += style.Success.Render("✓ "+a.flash) + "\n\n"
	}
	switch a.screen {
	case screenMenu:
		s += a.menu.view()
	case screenCatalog:
		s += a.catalog.view()
	case screenBasket:
		s += a.basket.view()
	case screenPayment:
		s += a.payment.view()
	case screenOrders:
		s += a.orders.view()
	}
	return tea.NewView(s + "\n")
}
