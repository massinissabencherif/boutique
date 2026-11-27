// Commande client : l'interface de la boutique pour les clients.
//
//	go run ./cmd/client
//
// BOUTIQUE_API donne l'adresse de l'API (défaut http://localhost:8080).
package main

import (
	"log"
	"os"

	tea "charm.land/bubbletea/v2"

	"boutique/internal/client"
	"boutique/internal/tui/customer"
)

func main() {
	apiURL := os.Getenv("BOUTIQUE_API")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}
	if _, err := tea.NewProgram(customer.New(client.New(apiURL))).Run(); err != nil {
		log.Fatal(err)
	}
}
