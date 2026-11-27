package admin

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

// usersScreen liste les utilisateurs.
type usersScreen struct {
	c     *client.Client
	users []shop.User
	table table.Model
	info  string
	err   error
}

type usersLoadedMsg struct {
	users []shop.User
	err   error
}

// userActionMsg porte le résultat d'une action faite depuis la liste (confirmation d'un compte).
type userActionMsg struct {
	info string
	err  error
}

func newUsers(c *client.Client, info string) usersScreen {
	cols := []table.Column{{Title: "ID", Width: 5}, {Title: "Email", Width: 30}, {Title: "Rôle", Width: 10}, {Title: "Confirmé", Width: 9}}
	return usersScreen{c: c, info: info, table: tui.NewTable(cols, nil)}
}

func (s usersScreen) Init() tea.Cmd {
	c := s.c
	return func() tea.Msg {
		users, err := c.Users()
		return usersLoadedMsg{users: users, err: err}
	}
}

func (s usersScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case usersLoadedMsg:
		s.users, s.err = msg.users, msg.err
		rows := []table.Row{}
		for _, u := range s.users {
			role, confirmed := "client", "non"
			if u.Role == shop.RoleAdmin {
				role = "admin"
			}
			if u.Confirmed {
				confirmed = "oui"
			}
			rows = append(rows, table.Row{strconv.FormatInt(u.ID, 10), u.Email, role, confirmed})
		}
		s.table.SetRows(rows)
		return s, nil
	case userActionMsg:
		s.info, s.err = msg.info, msg.err
		return s, s.Init() // on recharge la liste
	case tea.KeyPressMsg:
		u, selected := s.selected()
		switch msg.String() {
		case "esc":
			return s, tui.GoTo(newMenu(s.c))
		case "n":
			return s, tui.GoTo(newUserForm(s.c, shop.User{}))
		case "e":
			if selected {
				return s, tui.GoTo(newUserForm(s.c, u))
			}
		case "c":
			if selected {
				return s, s.confirm(u)
			}
		case "x", "delete":
			if selected {
				return s, tui.GoTo(newDeleteUser(s.c, u))
			}
		}
	}
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s usersScreen) confirm(u shop.User) tea.Cmd {
	c := s.c
	return func() tea.Msg {
		if err := c.ConfirmUser(u.ID); err != nil {
			return userActionMsg{err: err}
		}
		return userActionMsg{info: u.Email + " est confirmé"}
	}
}

func (s usersScreen) selected() (shop.User, bool) {
	i := s.table.Cursor()
	if i < 0 || i >= len(s.users) {
		return shop.User{}, false
	}
	return s.users[i], true
}

func (s usersScreen) View() tea.View {
	body := s.table.View()
	if s.info != "" {
		body = tui.Success.Render("✓ "+s.info) + "\n\n" + body
	}
	return tui.Page("Utilisateurs", body, "↑/↓ naviguer · n créer · e modifier · c confirmer · x supprimer · esc menu", s.err)
}

// newUserForm crée un utilisateur (u.ID == 0) ou modifie u.
func newUserForm(c *client.Client, u shop.User) tui.FormScreen {
	editing := u.ID != 0
	req := &shop.UserRequest{Email: u.Email, Role: u.Role}
	if req.Role == "" {
		req.Role = shop.RoleCustomer
	}
	title, passwordHelp := "Nouvel utilisateur", ""
	if editing {
		title, passwordHelp = "Modifier "+u.Email, "laisser vide pour ne pas le changer"
	}
	return tui.NewFormScreen(tui.FormScreen{
		Title: title,
		Build: func() *huh.Form {
			return tui.NewForm(huh.NewGroup(
				huh.NewInput().Title("Email").Value(&req.Email).Validate(func(v string) error {
					return shop.ValidateEmail(shop.NormalizeEmail(v))
				}),
				huh.NewInput().Title("Mot de passe").Description(passwordHelp).EchoMode(huh.EchoModePassword).Value(&req.Password).
					Validate(func(v string) error {
						if editing && v == "" {
							return nil
						}
						return shop.ValidatePassword(v)
					}),
				huh.NewSelect[shop.Role]().Title("Rôle").
					Options(huh.NewOption("Client", shop.RoleCustomer), huh.NewOption("Administrateur", shop.RoleAdmin)).
					Value(&req.Role),
			))
		},
		Submit: func() error {
			var err error
			if editing {
				_, err = c.UpdateUser(u.ID, *req)
			} else {
				_, err = c.CreateUser(*req)
			}
			return err
		},
		Done: func() tea.Cmd {
			if editing {
				return tui.GoTo(newUsers(c, req.Email+" modifié"))
			}
			return tui.GoTo(newUsers(c, req.Email+" créé (compte confirmé)"))
		},
		Back: func() tea.Cmd { return tui.GoTo(newUsers(c, "")) },
	})
}

// newDeleteUser demande confirmation avant de supprimer un compte.
func newDeleteUser(c *client.Client, u shop.User) tui.FormScreen {
	var sure bool
	return tui.NewFormScreen(tui.FormScreen{
		Title: "Supprimer " + u.Email,
		Build: func() *huh.Form {
			return tui.NewForm(huh.NewGroup(huh.NewConfirm().
				Title(fmt.Sprintf("Supprimer le compte %s ?", u.Email)).
				Description("Ses commandes sont conservées, avec son email.").
				Affirmative("Supprimer").Negative("Annuler").Value(&sure)))
		},
		Submit: func() error {
			if !sure {
				return nil
			}
			return c.DeleteUser(u.ID)
		},
		Done: func() tea.Cmd {
			if !sure {
				return tui.GoTo(newUsers(c, ""))
			}
			return tui.GoTo(newUsers(c, u.Email+" supprimé"))
		},
		Back: func() tea.Cmd { return tui.GoTo(newUsers(c, "")) },
	})
}
