package admin

import (
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// productsScreen affiche le catalogue.
type productsScreen struct {
	c        *client.Client
	products []shop.Product
	table    table.Model
	info     string
	err      error
}

type productsLoadedMsg struct {
	products []shop.Product
	err      error
}

func newProducts(c *client.Client, info string) productsScreen {
	cols := []table.Column{
		{Title: "Réf", Width: 10}, {Title: "Nom", Width: 20}, {Title: "Catégorie", Width: 14},
		{Title: "Prix HT", Width: 11}, {Title: "Prix TTC", Width: 11}, {Title: "Description", Width: 26},
	}
	return productsScreen{c: c, info: info, table: tui.NewTable(cols, nil)}
}

func (s productsScreen) Init() tea.Cmd {
	c := s.c
	return func() tea.Msg {
		products, err := c.SearchProducts(shop.ProductFilter{})
		return productsLoadedMsg{products: products, err: err}
	}
}

func (s productsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case productsLoadedMsg:
		s.products, s.err = msg.products, msg.err
		rows := []table.Row{}
		for _, p := range s.products {
			rows = append(rows, table.Row{p.Ref, p.Name, p.Category, shop.FormatEuros(p.PriceHT), shop.FormatEuros(p.PriceTTC), p.Description})
		}
		s.table.SetRows(rows)
		return s, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return s, tui.GoTo(newMenu(s.c))
		case "n":
			return s, tui.GoTo(newProductForm(s.c))
		}
	}
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s productsScreen) View() tea.View {
	body := s.table.View()
	if len(s.products) == 0 {
		body = "Le catalogue est vide."
	}
	if s.info != "" {
		body = tui.Success.Render("✓ "+s.info) + "\n\n" + body
	}
	return tui.Page("Produits", body, "↑/↓ naviguer · n ajouter un produit · esc menu", s.err)
}

// newProductForm ajoute un produit ; le prix est saisi en euros HT.
func newProductForm(c *client.Client) tui.FormScreen {
	var name, description, category, price string
	var created shop.Product
	return tui.NewFormScreen(tui.FormScreen{
		Title: "Nouveau produit",
		Build: func() *huh.Form {
			return tui.NewForm(huh.NewGroup(
				huh.NewInput().Title("Nom").Value(&name).Validate(huh.ValidateNotEmpty()),
				huh.NewInput().Title("Description").Value(&description),
				huh.NewInput().Title("Catégorie").Value(&category).Validate(huh.ValidateNotEmpty()),
				huh.NewInput().Title("Prix HT (€)").Placeholder("12,50").Value(&price).Validate(func(v string) error {
					_, err := shop.ParseEuros(v)
					return err
				}),
			))
		},
		Submit: func() error {
			cents, _ := shop.ParseEuros(price) // déjà validé dans le formulaire
			var err error
			created, err = c.CreateProduct(shop.ProductRequest{Name: name, Description: description, Category: category, PriceHT: cents})
			return err
		},
		Done: func() tea.Cmd {
			return tui.GoTo(newProducts(c, "Produit "+created.Ref+" créé : "+created.Name+" à "+shop.FormatEuros(created.PriceTTC)+" TTC"))
		},
		Back: func() tea.Cmd { return tui.GoTo(newProducts(c, "")) },
	})
}
