package admin

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// filters : le filtre de statut défile avec la touche f ("" = toutes les commandes).
var filters = append([]shop.OrderStatus{""}, shop.Statuses...)

// ordersScreen liste les commandes, avec le détail de celle qui est sélectionnée.
type ordersScreen struct {
	c      *client.Client
	filter int // position dans filters
	orders []shop.Order
	table  table.Model
	info   string
	err    error
}

type ordersLoadedMsg struct {
	orders []shop.Order
	err    error
}

func newOrders(c *client.Client, filter int, info string) ordersScreen {
	cols := []table.Column{
		{Title: "Réf", Width: 10}, {Title: "Client", Width: 22}, {Title: "Date", Width: 16},
		{Title: "Total", Width: 11}, {Title: "Statut", Width: 21}, {Title: "Raison", Width: 20},
	}
	return ordersScreen{c: c, filter: filter, info: info, table: tui.NewTable(cols, nil)}
}

func (s ordersScreen) Init() tea.Cmd {
	c, status := s.c, filters[s.filter]
	return func() tea.Msg {
		orders, err := c.AdminOrders(status)
		return ordersLoadedMsg{orders: orders, err: err}
	}
}

func (s ordersScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case ordersLoadedMsg:
		s.orders, s.err = msg.orders, msg.err
		rows := []table.Row{}
		for _, o := range s.orders {
			rows = append(rows, table.Row{o.Ref, o.UserEmail, o.CreatedAt.Local().Format("02/01/2006 15:04"),
				shop.FormatEuros(o.TotalTTC), o.Status.Label(), o.CancelReason})
		}
		s.table.SetRows(rows)
		return s, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return s, tui.GoTo(newMenu(s.c))
		case "f":
			s.filter = (s.filter + 1) % len(filters)
			s.info = ""
			return s, s.Init()
		case "n":
			return s, tui.GoTo(newOrderForm(s.c))
		case "s":
			order, ok := s.selected()
			if !ok {
				return s, nil
			}
			if len(shop.NextStatuses(order.Status)) == 0 {
				s.err = errors.New("aucun changement possible pour une commande " + order.Status.Label())
				return s, nil
			}
			return s, tui.GoTo(newStatusForm(s.c, order, s.filter))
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
	filter := "toutes"
	if f := filters[s.filter]; f != "" {
		filter = f.Label()
	}
	var b strings.Builder
	if s.info != "" {
		b.WriteString(tui.Success.Render("✓ "+s.info) + "\n\n")
	}
	b.WriteString(tui.Subtle.Render("Filtre : "+filter) + "\n\n")
	if len(s.orders) == 0 {
		b.WriteString("Aucune commande.")
	} else {
		b.WriteString(s.table.View())
	}
	if o, ok := s.selected(); ok {
		b.WriteString("\n\n" + tui.Subtle.Render(fmt.Sprintf("Détail de %s (panier %s) :", o.Ref, orDash(o.CartRef))))
		for _, it := range o.Items {
			b.WriteString(fmt.Sprintf("\n  %d × %s (%s) — %s", it.Quantity, it.Name, it.ProductRef, shop.FormatEuros(it.UnitPriceTTC)))
		}
	}
	return tui.Page("Commandes", b.String(), "↑/↓ naviguer · s changer le statut · n nouvelle commande · f filtrer · esc menu", s.err)
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// newStatusForm propose uniquement les statuts autorisés depuis le statut actuel.
// La raison n'est demandée que pour une annulation.
func newStatusForm(c *client.Client, order shop.Order, filter int) tui.FormScreen {
	status := new(shop.OrderStatus)
	reason := new(string)
	options := []huh.Option[shop.OrderStatus]{}
	for _, next := range shop.NextStatuses(order.Status) {
		options = append(options, huh.NewOption(next.Label(), next))
	}
	return tui.NewFormScreen(tui.FormScreen{
		Title: "Commande " + order.Ref,
		Info:  "Statut actuel : " + order.Status.Label(),
		Build: func() *huh.Form {
			return tui.NewForm(
				huh.NewGroup(huh.NewSelect[shop.OrderStatus]().Title("Nouveau statut").Options(options...).Value(status)),
				huh.NewGroup(huh.NewInput().Title("Raison de l'annulation").Value(reason).Validate(huh.ValidateNotEmpty())).
					WithHideFunc(func() bool { return *status != shop.StatusCancelled }),
			)
		},
		Submit: func() error {
			_, err := c.SetOrderStatus(order.Ref, *status, *reason)
			return err
		},
		Done: func() tea.Cmd {
			return tui.GoTo(newOrders(c, filter, fmt.Sprintf("Commande %s : %s", order.Ref, status.Label())))
		},
		Back: func() tea.Cmd { return tui.GoTo(newOrders(c, filter, "")) },
	})
}
