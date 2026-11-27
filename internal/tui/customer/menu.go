package customer

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// menu est le menu principal d'un client connecté.
type menu struct {
	c      *client.Client
	user   shop.User
	form   *huh.Form
	choice *string
}

func newMenu(c *client.Client, u shop.User) menu {
	choice := new(string)
	form := tui.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Bonjour "+u.Email).
			Options(
				huh.NewOption("Rechercher un produit", "search"),
				huh.NewOption("Mon panier", "cart"),
				huh.NewOption("Mes commandes", "orders"),
				huh.NewOption("Se déconnecter", "logout"),
			).
			Value(choice),
	))
	return menu{c: c, user: u, form: form, choice: choice}
}

func (m menu) Init() tea.Cmd {
	return m.form.Init()
}

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.form, cmd = tui.UpdateForm(m.form, msg)
	if m.form.State != huh.StateCompleted {
		return m, cmd
	}
	switch *m.choice {
	case "search":
		return m, tui.GoTo(newSearch(m.c, m.user))
	case "cart":
		return m, tui.GoTo(newCart(m.c, m.user, ""))
	case "orders":
		return m, tui.GoTo(newOrders(m.c, m.user, ""))
	default:
		m.c.Logout()
		return m, tui.GoTo(newWelcome(m.c))
	}
}

func (m menu) View() tea.View {
	return tui.Page("Menu", m.form.View(), "ctrl+c quitter", nil)
}
