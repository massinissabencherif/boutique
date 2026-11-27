package customer

import (
	tea "charm.land/bubbletea/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// menu est provisoire : il sera remplacé par le vrai menu (recherche, panier, commandes).
type menu struct {
	c    *client.Client
	user shop.User
}

func newMenu(c *client.Client, u shop.User) menu {
	return menu{c: c, user: u}
}

func (m menu) Init() tea.Cmd { return nil }

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "esc" {
		m.c.Logout()
		return m, tui.GoTo(newWelcome(m.c))
	}
	return m, nil
}

func (m menu) View() tea.View {
	return tui.Page("Menu", "Connecté en tant que "+m.user.Email, "esc se déconnecter", nil)
}
