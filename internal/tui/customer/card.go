package customer

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"boutique/internal/client"
	"boutique/internal/shop"
	"boutique/internal/tui"
)

// newCardScreen demande la carte bancaire puis appelle pay. Il sert à deux paiements :
// celui du panier (pay = c.Checkout) et celui d'une commande en attente (pay = c.PayOrder).
// Les vérifications de la carte sont faites par le serveur ; ses messages s'affichent ici.
func newCardScreen(c *client.Client, u shop.User, title string, total int64, pay func(shop.Card) (shop.Order, error), back func() tea.Cmd) tui.FormScreen {
	var card shop.Card
	var order shop.Order
	return tui.NewFormScreen(tui.FormScreen{
		Title: title,
		Info:  "Montant à payer : " + shop.FormatEuros(total) + " TTC",
		Build: func() *huh.Form {
			return tui.NewForm(huh.NewGroup(
				huh.NewInput().Title("Numéro de carte").Placeholder("4242 4242 4242 4242").Value(&card.Number).Validate(huh.ValidateNotEmpty()),
				huh.NewInput().Title("Date d'expiration").Placeholder("MM/AA").CharLimit(5).Value(&card.Expiry).Validate(huh.ValidateNotEmpty()),
				huh.NewInput().Title("CVC").CharLimit(3).EchoMode(huh.EchoModePassword).Value(&card.CVC).Validate(huh.ValidateNotEmpty()),
			))
		},
		Submit: func() error {
			var err error
			order, err = pay(card)
			return err
		},
		Done: func() tea.Cmd {
			return tui.GoTo(newOrders(c, u, "Commande "+order.Ref+" payée : "+shop.FormatEuros(order.TotalTTC)))
		},
		Back: back,
	})
}
