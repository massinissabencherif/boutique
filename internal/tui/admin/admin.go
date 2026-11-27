// Package admin est l'interface en ligne de commande des administrateurs :
// gestion des commandes, des utilisateurs et des produits.
package admin

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// New renvoie l'application d'administration, qui démarre sur la connexion.
func New(c *client.Client) tea.Model {
	return tui.NewApp(newLogin(c))
}

// newLogin : seul un compte administrateur peut entrer.
func newLogin(c *client.Client) tui.FormScreen {
	var email, password string
	return tui.NewFormScreen(tui.FormScreen{
		Title: "Administration · Connexion",
		Build: func() *huh.Form {
			return tui.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email").Value(&email).Validate(huh.ValidateNotEmpty()),
				huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&password).Validate(huh.ValidateNotEmpty()),
			))
		},
		Submit: func() error {
			u, err := c.Login(email, password)
			if err != nil {
				return err
			}
			if u.Role != shop.RoleAdmin {
				c.Logout()
				return errors.New("accès réservé aux administrateurs")
			}
			return nil
		},
		Done: func() tea.Cmd { return tui.GoTo(newMenu(c)) },
	})
}

// menu est le menu principal de l'administration.
type menu struct {
	c      *client.Client
	form   *huh.Form
	choice *string
}

func newMenu(c *client.Client) menu {
	choice := new(string)
	form := tui.NewForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Que voulez-vous gérer ?").
			Options(
				huh.NewOption("Commandes", "orders"),
				huh.NewOption("Utilisateurs", "users"),
				huh.NewOption("Produits", "products"),
				huh.NewOption("Se déconnecter", "logout"),
			).
			Value(choice),
	))
	return menu{c: c, form: form, choice: choice}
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
	case "orders":
		return m, tui.GoTo(newOrders(m.c, 0, ""))
	case "users":
		return m, tui.GoTo(newUsers(m.c, ""))
	case "products":
		return m, tui.GoTo(newProducts(m.c, ""))
	default:
		m.c.Logout()
		return m, tui.GoTo(newLogin(m.c))
	}
}

func (m menu) View() tea.View {
	return tui.Page("Administration", m.form.View(), "ctrl+c quitter", nil)
}
