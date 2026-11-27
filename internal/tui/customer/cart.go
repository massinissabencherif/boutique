package customer

import (
	"errors"
	"strconv"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// cartScreen affiche le panier. Chaque modification part au serveur, qui renvoie le panier à jour.
type cartScreen struct {
	c     *client.Client
	user  shop.User
	cart  shop.Cart
	table table.Model
	info  string
	err   error
}

type cartLoadedMsg struct {
	cart shop.Cart
	err  error
}

func newCart(c *client.Client, u shop.User, info string) cartScreen {
	cols := []table.Column{
		{Title: "Réf", Width: 10}, {Title: "Produit", Width: 22}, {Title: "Prix TTC", Width: 11},
		{Title: "Qté", Width: 5}, {Title: "Sous-total", Width: 12},
	}
	return cartScreen{c: c, user: u, info: info, table: tui.NewTable(cols, nil)}
}

func (s cartScreen) Init() tea.Cmd {
	c := s.c
	return func() tea.Msg {
		cart, err := c.Cart()
		return cartLoadedMsg{cart: cart, err: err}
	}
}

// setQuantity change la quantité d'une ligne (0 la retire) et renvoie le panier à jour.
func (s cartScreen) setQuantity(item shop.CartItem, qty int) tea.Cmd {
	c := s.c
	return func() tea.Msg {
		cart, err := c.SetCartQuantity(item.Product.Ref, qty)
		return cartLoadedMsg{cart: cart, err: err}
	}
}

func (s cartScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case cartLoadedMsg:
		s.err = msg.err
		if msg.err == nil {
			s.cart = msg.cart
			rows := []table.Row{}
			for _, it := range s.cart.Items {
				rows = append(rows, table.Row{it.Product.Ref, it.Product.Name, shop.FormatEuros(it.Product.PriceTTC),
					strconv.Itoa(it.Quantity), shop.FormatEuros(it.Product.PriceTTC * int64(it.Quantity))})
			}
			s.table.SetRows(rows)
		}
		return s, nil
	case tea.KeyPressMsg:
		item, selected := s.selected()
		switch msg.String() {
		case "esc":
			return s, tui.GoTo(newMenu(s.c, s.user))
		case "+":
			if selected {
				return s, s.setQuantity(item, item.Quantity+1)
			}
		case "-":
			if selected {
				return s, s.setQuantity(item, item.Quantity-1)
			}
		case "x", "delete":
			if selected {
				return s, s.setQuantity(item, 0)
			}
		case "p":
			if len(s.cart.Items) == 0 {
				s.err = errors.New("votre panier est vide")
				return s, nil
			}
			back := func() tea.Cmd { return tui.GoTo(newCart(s.c, s.user, "")) }
			return s, tui.GoTo(newCardScreen(s.c, s.user, "Payer le panier "+s.cart.Ref, s.cart.TotalTTC, s.c.Checkout, back))
		}
	}
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s cartScreen) selected() (shop.CartItem, bool) {
	i := s.table.Cursor()
	if i < 0 || i >= len(s.cart.Items) {
		return shop.CartItem{}, false
	}
	return s.cart.Items[i], true
}

func (s cartScreen) View() tea.View {
	body := "Votre panier est vide."
	if len(s.cart.Items) > 0 {
		body = tui.Subtle.Render("Panier "+s.cart.Ref) + "\n\n" + s.table.View() +
			"\n\n" + tui.Title.Render("Total TTC : "+shop.FormatEuros(s.cart.TotalTTC)) + tui.Subtle.Render("  (livraison offerte)")
	}
	if s.info != "" {
		body = tui.Success.Render("✓ "+s.info) + "\n\n" + body
	}
	return tui.Page("Mon panier", body, "↑/↓ naviguer · + / - quantité · x retirer · p payer · esc menu", s.err)
}
