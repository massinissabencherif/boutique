package customer

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// newSearch : tous les critères sont facultatifs ; sans critère, on obtient tout le catalogue.
func newSearch(c *client.Client, u shop.User) tui.FormScreen {
	var name, description, category, minHT, maxHT, minTTC, maxTTC string
	var found []shop.Product
	price := func(title string, value *string) *huh.Input {
		return huh.NewInput().Title(title).Placeholder("en euros, facultatif").Value(value).Validate(validateOptionalEuros)
	}
	return tui.NewFormScreen(tui.FormScreen{
		Title: "Rechercher un produit",
		Build: func() *huh.Form {
			return tui.NewForm(huh.NewGroup(
				huh.NewInput().Title("Nom contient").Value(&name),
				huh.NewInput().Title("Description contient").Value(&description),
				huh.NewInput().Title("Catégorie").Value(&category),
				price("Prix HT minimum", &minHT),
				price("Prix HT maximum", &maxHT),
				price("Prix TTC minimum", &minTTC),
				price("Prix TTC maximum", &maxTTC),
			))
		},
		Submit: func() error {
			f := shop.ProductFilter{Name: name, Description: description, Category: category}
			f.MinHT, _ = optionalEuros(minHT) // déjà validés dans le formulaire
			f.MaxHT, _ = optionalEuros(maxHT)
			f.MinTTC, _ = optionalEuros(minTTC)
			f.MaxTTC, _ = optionalEuros(maxTTC)
			var err error
			found, err = c.SearchProducts(f)
			return err
		},
		Done: func() tea.Cmd { return tui.GoTo(newResults(c, u, found, "")) },
		Back: func() tea.Cmd { return tui.GoTo(newMenu(c, u)) },
	})
}

// optionalEuros convertit une saisie en euros ; vide = 0 (critère ignoré).
func optionalEuros(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	return shop.ParseEuros(s)
}

func validateOptionalEuros(s string) error {
	_, err := optionalEuros(s)
	return err
}

// results affiche les produits trouvés ; entrée ajoute le produit sélectionné au panier.
type results struct {
	c        *client.Client
	user     shop.User
	products []shop.Product
	table    table.Model
	info     string
}

func newResults(c *client.Client, u shop.User, products []shop.Product, info string) results {
	cols := []table.Column{
		{Title: "Réf", Width: 10}, {Title: "Nom", Width: 20}, {Title: "Catégorie", Width: 14},
		{Title: "Prix HT", Width: 11}, {Title: "Prix TTC", Width: 11}, {Title: "Description", Width: 26},
	}
	rows := []table.Row{}
	for _, p := range products {
		rows = append(rows, table.Row{p.Ref, p.Name, p.Category, shop.FormatEuros(p.PriceHT), shop.FormatEuros(p.PriceTTC), p.Description})
	}
	return results{c: c, user: u, products: products, info: info, table: tui.NewTable(cols, rows)}
}

func (r results) Init() tea.Cmd { return nil }

func (r results) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			return r, tui.GoTo(newMenu(r.c, r.user))
		case "/":
			return r, tui.GoTo(newSearch(r.c, r.user))
		case "enter":
			if i := r.table.Cursor(); i >= 0 && i < len(r.products) {
				return r, tui.GoTo(newAddToCart(r.c, r.user, r.products, r.products[i]))
			}
		}
	}
	var cmd tea.Cmd
	r.table, cmd = r.table.Update(msg)
	return r, cmd
}

func (r results) View() tea.View {
	body := r.table.View()
	if len(r.products) == 0 {
		body = "Aucun produit ne correspond à votre recherche."
	}
	if r.info != "" {
		body = tui.Success.Render("✓ "+r.info) + "\n\n" + body
	}
	return tui.Page(fmt.Sprintf("Résultats (%d)", len(r.products)), body,
		"↑/↓ naviguer · entrée ajouter au panier · / nouvelle recherche · esc menu", nil)
}

// newAddToCart demande la quantité, puis revient aux résultats.
func newAddToCart(c *client.Client, u shop.User, products []shop.Product, p shop.Product) tui.FormScreen {
	quantity := "1"
	return tui.NewFormScreen(tui.FormScreen{
		Title: "Ajouter au panier",
		Info:  fmt.Sprintf("%s — %s TTC", p.Name, shop.FormatEuros(p.PriceTTC)),
		Build: func() *huh.Form {
			return tui.NewForm(huh.NewGroup(huh.NewInput().Title("Quantité").Value(&quantity).Validate(tui.ValidateQuantity)))
		},
		Submit: func() error {
			qty, _ := strconv.Atoi(quantity) // déjà validé
			_, err := c.AddToCart(p.Ref, qty)
			return err
		},
		Done: func() tea.Cmd {
			return tui.GoTo(newResults(c, u, products, fmt.Sprintf("%s × %s ajouté au panier", quantity, p.Name)))
		},
		Back: func() tea.Cmd { return tui.GoTo(newResults(c, u, products, "")) },
	})
}
