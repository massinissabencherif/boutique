package admin

import (
	"errors"
	"fmt"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// Créer une commande pour un client se fait en plusieurs écrans :
//  1. orderFormLoader charge les clients et les produits ;
//  2. un écran par produit ajouté (le premier demande aussi le client),
//     jusqu'à ce qu'on réponde « non » à « ajouter un autre produit ? ».

// orderDraft est la commande en cours de saisie, partagée par les écrans successifs.
type orderDraft struct {
	userID int64
	lines  []shop.Line
}

type orderFormLoader struct {
	c   *client.Client
	err error
}

type orderDataMsg struct {
	customers []shop.User
	products  []shop.Product
	err       error
}

func newOrderForm(c *client.Client) orderFormLoader {
	return orderFormLoader{c: c}
}

func (l orderFormLoader) Init() tea.Cmd {
	c := l.c
	return func() tea.Msg {
		users, err := c.Users()
		if err != nil {
			return orderDataMsg{err: err}
		}
		products, err := c.SearchProducts(shop.ProductFilter{})
		customers := []shop.User{}
		for _, u := range users {
			if u.Role == shop.RoleCustomer {
				customers = append(customers, u)
			}
		}
		return orderDataMsg{customers: customers, products: products, err: err}
	}
}

func (l orderFormLoader) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case orderDataMsg:
		switch {
		case msg.err != nil:
			l.err = msg.err
		case len(msg.customers) == 0:
			l.err = errors.New("aucun client : créez d'abord un utilisateur")
		case len(msg.products) == 0:
			l.err = errors.New("aucun produit : ajoutez d'abord un produit")
		default:
			return l, tui.GoTo(newOrderLine(l.c, msg.customers, msg.products, &orderDraft{}))
		}
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return l, tui.GoTo(newOrders(l.c, 0, ""))
		}
	}
	return l, nil
}

func (l orderFormLoader) View() tea.View {
	return tui.Page("Nouvelle commande", "Chargement des clients et des produits…", "esc retour", l.err)
}

// newOrderLine demande un produit et sa quantité (et le client, pour le premier produit).
func newOrderLine(c *client.Client, customers []shop.User, products []shop.Product, draft *orderDraft) tui.FormScreen {
	first := len(draft.lines) == 0
	var productRef, quantity string
	var more bool

	customerOptions := []huh.Option[int64]{}
	for _, u := range customers {
		customerOptions = append(customerOptions, huh.NewOption(u.Email, u.ID))
	}
	productOptions := []huh.Option[string]{}
	for _, p := range products {
		label := fmt.Sprintf("%s — %s (%s)", p.Name, shop.FormatEuros(p.PriceTTC), p.Ref)
		productOptions = append(productOptions, huh.NewOption(label, p.Ref))
	}

	info := ""
	if !first {
		info = fmt.Sprintf("%d produit(s) déjà dans la commande", len(draft.lines))
	}
	return tui.NewFormScreen(tui.FormScreen{
		Title: "Nouvelle commande",
		Info:  info,
		Build: func() *huh.Form {
			fields := []huh.Field{}
			if first {
				fields = append(fields, huh.NewSelect[int64]().Title("Client").Options(customerOptions...).Value(&draft.userID))
			}
			fields = append(fields,
				huh.NewSelect[string]().Title("Produit").Options(productOptions...).Value(&productRef),
				huh.NewInput().Title("Quantité").Value(&quantity).Validate(validateQuantity),
				huh.NewConfirm().Title("Ajouter un autre produit ?").Affirmative("Oui").Negative("Non, créer la commande").Value(&more),
			)
			return tui.NewForm(huh.NewGroup(fields...))
		},
		Submit: func() error {
			qty, _ := strconv.Atoi(quantity) // déjà validé par validateQuantity
			lines := append(draft.lines, shop.Line{ProductRef: productRef, Quantity: qty})
			if !more {
				if _, err := c.AdminCreateOrder(draft.userID, lines); err != nil {
					return err
				}
			}
			draft.lines = lines
			return nil
		},
		Done: func() tea.Cmd {
			if more {
				return tui.GoTo(newOrderLine(c, customers, products, draft))
			}
			return tui.GoTo(newOrders(c, 0, "Commande créée (en attente de paiement par le client)"))
		},
		Back: func() tea.Cmd { return tui.GoTo(newOrders(c, 0, "")) },
	})
}

// validateQuantity accepte un entier strictement positif.
func validateQuantity(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return errors.New("entrez un nombre entier supérieur à 0")
	}
	return nil
}
