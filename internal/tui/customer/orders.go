package customer

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// ordersScreen affiche les commandes du client, avec le détail de celle qui est sélectionnée.
type ordersScreen struct {
	c      *client.Client
	user   shop.User
	orders []shop.Order
	table  table.Model
	info   string
	err    error
}

type ordersLoadedMsg struct {
	orders []shop.Order
	err    error
}

func newOrders(c *client.Client, u shop.User, info string) ordersScreen {
	cols := []table.Column{
		{Title: "Réf", Width: 10}, {Title: "Date", Width: 16}, {Title: "Total TTC", Width: 11},
		{Title: "Statut", Width: 21}, {Title: "Raison de l'annulation", Width: 24},
	}
	return ordersScreen{c: c, user: u, info: info, table: tui.NewTable(cols, nil)}
}

func (s ordersScreen) Init() tea.Cmd {
	c := s.c
	return func() tea.Msg {
		orders, err := c.Orders()
		return ordersLoadedMsg{orders: orders, err: err}
	}
}

func (s ordersScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case ordersLoadedMsg:
		s.orders, s.err = msg.orders, msg.err
		rows := []table.Row{}
		for _, o := range s.orders {
			rows = append(rows, table.Row{o.Ref, o.CreatedAt.Local().Format("02/01/2006 15:04"),
				shop.FormatEuros(o.TotalTTC), o.Status.Label(), o.CancelReason})
		}
		s.table.SetRows(rows)
		return s, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return s, tui.GoTo(newMenu(s.c, s.user))
		case "p":
			if o, ok := s.selected(); ok && o.Status == shop.StatusPending {
				c, ref := s.c, o.Ref
				pay := func(card shop.Card) (shop.Order, error) { return c.PayOrder(ref, card) }
				back := func() tea.Cmd { return tui.GoTo(newOrders(c, s.user, "")) }
				return s, tui.GoTo(newCardScreen(c, s.user, "Payer la commande "+ref, o.TotalTTC, pay, back))
			}
		}
	}
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s ordersScreen) selected() (shop.Order, bool) {
	i := s.table.Cursor()
	if i < 0 || i >= len(s.orders) {
		return shop.Order{}, false
	}
	return s.orders[i], true
}

func (s ordersScreen) View() tea.View {
	var b strings.Builder
	if s.info != "" {
		b.WriteString(tui.Success.Render("✓ "+s.info) + "\n\n")
	}
	if len(s.orders) == 0 {
		b.WriteString("Vous n'avez pas encore de commande.")
	} else {
		b.WriteString(s.table.View())
	}
	help := "↑/↓ naviguer · esc menu"
	if o, ok := s.selected(); ok {
		b.WriteString("\n\n" + tui.Subtle.Render("Détail de "+o.Ref+" :"))
		for _, it := range o.Items {
			b.WriteString(fmt.Sprintf("\n  %d × %s — %s", it.Quantity, it.Name, shop.FormatEuros(it.UnitPriceTTC)))
		}
		if o.Status == shop.StatusPending {
			help = "↑/↓ naviguer · p payer cette commande · esc menu"
		}
	}
	return tui.Page("Mes commandes", b.String(), help, s.err)
}
