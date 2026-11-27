// Package customer est l'interface en ligne de commande des clients :
// inscription, connexion, recherche, panier, paiement et commandes.
package customer

import (
	tea "charm.land/bubbletea/v2"

	"boutique/internal/client"
	"boutique/internal/tui"
)

// New renvoie l'application client, qui démarre sur l'écran d'accueil.
func New(c *client.Client) tea.Model {
	return tui.NewApp(newWelcome(c))
}
