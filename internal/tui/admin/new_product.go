package admin

import (
	"errors"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"shop/internal/apiclient"
	"shop/internal/models"
	"shop/internal/tui/style"
)

// ---------------------------------------------------------------------------
// Création du produit (en arrière-plan)
// ---------------------------------------------------------------------------

type productCreatedMsg struct{ product *models.Product }
type createErrorMsg struct{ err error }

func createProductCmd(api *apiclient.Client, p apiclient.NewProduct) tea.Cmd {
	return func() tea.Msg {
		created, err := api.CreateProduct(p)
		if err != nil {
			return createErrorMsg{err}
		}
		return productCreatedMsg{created}
	}
}

// ---------------------------------------------------------------------------
// Écran "Nouveau produit" : un formulaire huh
// ---------------------------------------------------------------------------

// productInput : ce que l'admin a tapé (en texte), pour pouvoir
// réafficher le formulaire pré-rempli après une erreur.
type productInput struct {
	Name, Description, Category, Price, VAT string
}

type newProductModel struct {
	api    *apiclient.Client
	form   *huh.Form
	input  productInput
	saving bool
	err    string
}

func newNewProduct(api *apiclient.Client, in productInput) (newProductModel, tea.Cmd) {
	m := newProductModel{api: api, form: newProductForm(in), input: in}
	return m, m.form.Init()
}

func newProductForm(in productInput) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("name").Title("Nom").
				Value(&in.Name).Validate(required),
			huh.NewInput().Key("description").Title("Description").
				Value(&in.Description),
			huh.NewInput().Key("category").Title("Catégorie").
				Value(&in.Category).Validate(required),
			huh.NewInput().Key("price").Title("Prix HT (€)").Placeholder("12,50").
				Value(&in.Price).Validate(func(s string) error { _, err := parseEuros(s); return err }),
			huh.NewInput().Key("vat").Title("TVA (%)").
				Value(&in.VAT).Validate(func(s string) error { _, err := parseVAT(s); return err }),
		),
	).WithShowHelp(false)
}

func (m newProductModel) update(msg tea.Msg) (newProductModel, tea.Cmd) {
	switch msg := msg.(type) {
	case createErrorMsg:
		// Erreur de l'API : on réaffiche le formulaire avec ce qui avait été tapé
		m.saving = false
		m.err = msg.err.Error()
		m.form = newProductForm(m.input)
		return m, m.form.Init()

	case tea.KeyPressMsg:
		if msg.String() == "esc" && !m.saving {
			return m, goTo(screenProducts)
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

	// Formulaire validé : les Validate ont déjà vérifié les valeurs,
	// les conversions ne peuvent plus échouer ici.
	m.input = productInput{
		Name:        m.form.GetString("name"),
		Description: m.form.GetString("description"),
		Category:    m.form.GetString("category"),
		Price:       m.form.GetString("price"),
		VAT:         m.form.GetString("vat"),
	}
	price, _ := parseEuros(m.input.Price)
	vat, _ := parseVAT(m.input.VAT)

	m.saving = true
	m.err = ""
	return m, createProductCmd(m.api, apiclient.NewProduct{
		Name:        strings.TrimSpace(m.input.Name),
		Description: strings.TrimSpace(m.input.Description),
		Category:    strings.TrimSpace(m.input.Category),
		PriceHT:     price,
		VATRate:     vat,
	})
}

func (m newProductModel) view() string {
	s := "Nouveau produit\n\n"
	if m.saving {
		return s + "Enregistrement…\n"
	}
	s += m.form.View()
	if m.err != "" {
		s += "\n" + style.Error.Render("✗ "+m.err)
	}
	return s + "\n" + style.Help.Render("entrée : champ suivant / valider • esc : annuler")
}

// ---------------------------------------------------------------------------
// Validation / conversion des saisies
// ---------------------------------------------------------------------------

func required(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("champ obligatoire")
	}
	return nil
}

// parseEuros convertit "12,50" ou "12.50" ou "12" en centimes (1250),
// sans passer par un float (pas d'erreur d'arrondi).
func parseEuros(s string) (int64, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	errFormat := errors.New("prix invalide (ex. 12,50)")

	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(frac) > 2 {
		return 0, errFormat
	}
	for len(frac) < 2 {
		frac += "0" // "12.5" -> 50 centimes
	}
	e, err1 := strconv.ParseInt(whole, 10, 64)
	c, err2 := strconv.ParseInt(frac, 10, 64)
	if err1 != nil || err2 != nil || e < 0 || c < 0 {
		return 0, errFormat
	}
	return e*100 + c, nil
}

func parseVAT(s string) (int64, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || v < 0 || v > 100 {
		return 0, errors.New("TVA invalide (entier entre 0 et 100)")
	}
	return v, nil
}
