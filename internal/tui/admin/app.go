// Package admin contient l'interface Bubble Tea du CLI administrateur.
//
// Organisation : un model RACINE (App) qui sait quel écran est affiché,
// et un model par écran (login, menu, produits, nouveau produit).
// App reçoit tous les messages et les transmet à l'écran courant.
// Pour changer d'écran, un écran renvoie la commande goTo(...).
package admin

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
	screenProducts
	screenNewProduct
	screenUsers
	screenUserForm
	screenOrders
	screenOrderStatus
	screenOrderForm
)

// ---------------------------------------------------------------------------
// Navigation : changer d'écran = envoyer un message goToMsg
// ---------------------------------------------------------------------------

type goToMsg struct{ to screen }

func goTo(s screen) tea.Cmd {
	return func() tea.Msg { return goToMsg{s} }
}

// logoutCmd supprime la session côté serveur, en arrière-plan.
func logoutCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		api.Logout()
		return nil
	}
}

// ---------------------------------------------------------------------------
// App : le model racine
// ---------------------------------------------------------------------------

const loginTitle = "🔧 Shop Admin — Connexion"

type App struct {
	api    *apiclient.Client
	user   *models.User
	screen screen
	flash  string // message de succès affiché en haut (ex. "Produit créé")

	// un model par écran
	login      login.Model
	menu       menuModel
	products   productsModel
	newProduct newProductModel
	users      usersModel
	userForm   userFormModel
	orders     ordersModel
	statusForm statusFormModel
	orderForm  orderFormModel
}

func New(api *apiclient.Client) App {
	return App{api: api, screen: screenLogin, login: login.New(api, loginTitle)}
}

func (a App) Init() tea.Cmd {
	return a.login.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Messages traités par la racine, quel que soit l'écran
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
	case goToMsg:
		a.flash = ""
		return a.open(msg.to)
	case productCreatedMsg:
		a, cmd := a.open(screenProducts)
		a.flash = "Produit " + msg.product.Ref + " créé : " + msg.product.Name
		return a, cmd
	case openUserFormMsg:
		a.flash = ""
		a.screen = screenUserForm
		var cmd tea.Cmd
		a.userForm, cmd = newUserForm(a.api, msg.user)
		return a, cmd
	case userDoneMsg:
		a, cmd := a.open(screenUsers)
		a.flash = msg.info
		return a, cmd
	case openStatusFormMsg:
		a.flash = ""
		a.screen = screenOrderStatus
		var cmd tea.Cmd
		a.statusForm, cmd = newStatusForm(a.api, msg.order)
		return a, cmd
	case orderDoneMsg:
		a, cmd := a.open(screenOrders)
		a.flash = msg.info
		return a, cmd
	case logoutMsg:
		a.user = nil
		a.login = login.New(a.api, loginTitle)
		a.screen = screenLogin
		return a, tea.Batch(logoutCmd(a.api), a.login.Init())
	}

	// Les autres messages vont à l'écran courant
	var cmd tea.Cmd
	switch a.screen {
	case screenLogin:
		return a.updateLogin(msg)
	case screenMenu:
		a.menu, cmd = a.menu.update(msg)
	case screenProducts:
		a.products, cmd = a.products.update(msg)
	case screenNewProduct:
		a.newProduct, cmd = a.newProduct.update(msg)
	case screenUsers:
		a.users, cmd = a.users.update(msg)
	case screenUserForm:
		a.userForm, cmd = a.userForm.update(msg)
	case screenOrders:
		a.orders, cmd = a.orders.update(msg)
	case screenOrderStatus:
		a.statusForm, cmd = a.statusForm.update(msg)
	case screenOrderForm:
		a.orderForm, cmd = a.orderForm.update(msg)
	}
	return a, cmd
}

// updateLogin transmet le message à l'écran de connexion, puis regarde si
// la connexion vient de réussir. Seuls les admins peuvent entrer.
func (a App) updateLogin(msg tea.Msg) (tea.Model, tea.Cmd) {
	m, cmd := a.login.Update(msg)
	a.login = m.(login.Model)

	user := a.login.User()
	if user == nil {
		return a, cmd
	}
	if user.Role != "admin" {
		// Connecté mais pas admin : on ferme la session et on recommence.
		a.login = login.New(a.api, loginTitle).WithError("accès réservé aux administrateurs")
		return a, tea.Batch(logoutCmd(a.api), a.login.Init())
	}
	a.user = user
	return a.open(screenMenu)
}

// open crée l'écran demandé (à neuf) et renvoie sa commande de démarrage.
func (a App) open(s screen) (App, tea.Cmd) {
	a.screen = s
	var cmd tea.Cmd
	switch s {
	case screenMenu:
		a.menu, cmd = newMenu()
	case screenProducts:
		a.products, cmd = newProducts(a.api)
	case screenNewProduct:
		a.newProduct, cmd = newNewProduct(a.api, productInput{VAT: "20"})
	case screenUsers:
		a.users, cmd = newUsers(a.api)
	case screenOrders:
		a.orders, cmd = newOrders(a.api)
	case screenOrderForm:
		a.orderForm, cmd = newOrderForm(a.api)
	}
	return a, cmd
}

func (a App) View() tea.View {
	if a.screen == screenLogin {
		return a.login.View()
	}

	s := style.Header("🔧 Shop Admin", a.user.Email)
	if a.flash != "" {
		s += style.Success.Render("✓ "+a.flash) + "\n\n"
	}

	switch a.screen {
	case screenMenu:
		s += a.menu.view()
	case screenProducts:
		s += a.products.view()
	case screenNewProduct:
		s += a.newProduct.view()
	case screenUsers:
		s += a.users.view()
	case screenUserForm:
		s += a.userForm.view()
	case screenOrders:
		s += a.orders.view()
	case screenOrderStatus:
		s += a.statusForm.view()
	case screenOrderForm:
		s += a.orderForm.view()
	}
	return tea.NewView(s + "\n")
}
