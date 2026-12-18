package admin

import (
	"errors"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/format"
	"shop/internal/tui/style"
)

// Formulaire "Nouvelle commande" pour le compte d'un client, en 2 étapes :
//   1. le client et les produits (cases à cocher)
//   2. la quantité de chaque produit coché, puis le statut initial
//
// Pourquoi 2 formulaires : les champs d'un formulaire huh sont fixés à sa création.
// On ne connaît le nombre de champs « quantité » qu'une fois les produits cochés.
// Il faut aussi charger la liste des clients et des produits avant l'étape 1.

type orderFormDataMsg struct {
	users    []models.User
	products []models.Product
}

func loadOrderFormDataCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		users, err := api.ListUsers()
		if err != nil {
			return ordersErrorMsg{err}
		}
		products, err := api.SearchProducts(apiclient.ProductSearch{})
		if err != nil {
			return ordersErrorMsg{err}
		}
		return orderFormDataMsg{users, products}
	}
}

type orderFormModel struct {
	api    *apiclient.Client
	data   *orderFormDataMsg // nil tant que la liste n'est pas chargée
	form   *huh.Form
	step   int // 1 : client et produits, 2 : quantités et statut
	userID int64
	chosen []models.Product // les produits cochés à l'étape 1
	saving bool
	err    string
}

func newOrderForm(api *apiclient.Client) (orderFormModel, tea.Cmd) {
	return orderFormModel{api: api}, loadOrderFormDataCmd(api)
}

// buildChoiceForm : étape 1.
func buildChoiceForm(data *orderFormDataMsg) *huh.Form {
	var clients []huh.Option[int64]
	for _, u := range data.users {
		if u.Role == "client" {
			clients = append(clients, huh.NewOption(u.Email, u.ID))
		}
	}
	var products []huh.Option[string]
	for _, p := range data.products {
		products = append(products, huh.NewOption(p.Name+" — "+format.Euros(p.PriceTTC), p.Ref))
	}

	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int64]().Key("user").Title("Client").Options(clients...),
			huh.NewMultiSelect[string]().Key("products").Title("Produits (espace : cocher)").
				Options(products...).Height(8).
				Validate(func(refs []string) error {
					if len(refs) == 0 {
						return errors.New("choisissez au moins un produit")
					}
					return nil
				}),
		),
	).WithShowHelp(false)
}

// buildQuantityForm : étape 2, un champ « quantité » par produit coché (clé = sa référence),
// puis le statut et, pour « annulé », la raison.
func buildQuantityForm(chosen []models.Product) *huh.Form {
	var fields []huh.Field
	for _, p := range chosen {
		quantity := "1"
		fields = append(fields, huh.NewInput().Key(p.Ref).
			Title("Quantité : "+p.Name+" ("+format.Euros(p.PriceTTC)+")").
			Value(&quantity).
			Validate(func(s string) error {
				_, err := parseQuantity(s)
				return err
			}))
	}

	status := "pending"
	statusGroup, reasonGroup := statusFields(&status, "")
	return huh.NewForm(huh.NewGroup(fields...), statusGroup, reasonGroup).WithShowHelp(false)
}

func hasClient(users []models.User) bool {
	for _, u := range users {
		if u.Role == "client" {
			return true
		}
	}
	return false
}

func parseQuantity(s string) (int64, error) {
	q, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || q < 1 || q > 999 {
		return 0, errors.New("quantité entre 1 et 999")
	}
	return q, nil
}

// restart revient à l'étape 1 avec un formulaire vide.
func (m orderFormModel) restart() (orderFormModel, tea.Cmd) {
	m.step = 1
	m.chosen = nil
	m.form = buildChoiceForm(m.data)
	return m, m.form.Init()
}

func (m orderFormModel) update(msg tea.Msg) (orderFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case orderFormDataMsg:
		if len(msg.products) == 0 || !hasClient(msg.users) {
			m.err = "il faut au moins un client et un produit pour créer une commande"
			return m, nil
		}
		m.data = &msg
		return m.restart()

	case ordersErrorMsg:
		m.saving = false
		m.err = msg.err.Error()
		if m.data == nil { // le chargement a échoué : pas de formulaire à afficher
			return m, nil
		}
		return m.restart()

	case tea.KeyPressMsg:
		if msg.String() == "esc" && !m.saving {
			return m, goTo(screenOrders)
		}
	}
	if m.saving || m.form == nil {
		return m, nil
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}

	if m.step == 1 {
		// On garde le client et les produits cochés, puis on passe aux quantités.
		m.userID = m.form.Get("user").(int64)
		refs := m.form.Get("products").([]string)
		m.chosen = nil
		for _, p := range m.data.products {
			for _, ref := range refs {
				if p.Ref == ref {
					m.chosen = append(m.chosen, p)
				}
			}
		}
		m.step = 2
		m.form = buildQuantityForm(m.chosen)
		return m, m.form.Init()
	}

	order := apiclient.NewOrder{
		UserID: m.userID,
		Status: m.form.GetString("status"),
		Reason: m.form.GetString("reason"),
	}
	for _, p := range m.chosen {
		qty, _ := parseQuantity(m.form.GetString(p.Ref)) // déjà validée par le formulaire
		order.Items = append(order.Items, apiclient.NewOrderItem{ProductRef: p.Ref, Quantity: qty})
	}

	m.saving = true
	m.err = ""
	return m, func() tea.Msg {
		ref, err := m.api.CreateOrder(order)
		if err != nil {
			return ordersErrorMsg{err}
		}
		return orderDoneMsg{"Commande " + ref + " créée"}
	}
}

func (m orderFormModel) view() string {
	s := "Nouvelle commande\n\n"
	if m.step == 2 {
		s = "Nouvelle commande : quantités et statut\n\n"
	}
	switch {
	case m.saving:
		return s + "Enregistrement…\n"
	case m.form == nil && m.err == "":
		return s + "Chargement des clients et des produits…\n"
	case m.form != nil:
		s += m.form.View()
	}
	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err)
	}
	help := "entrée : valider • espace : cocher un produit • esc : annuler"
	if m.step == 2 {
		help = "entrée : champ suivant / valider • esc : annuler"
	}
	return s + "\n" + style.Help.Render(help)
}
