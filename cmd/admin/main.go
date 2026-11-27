// Commande admin : l'interface d'administration de la boutique.
//
//	go run ./cmd/admin
//
// BOUTIQUE_API donne l'adresse de l'API (défaut http://localhost:8080).
package main

import (
	"log"
	"os"

	tea "charm.land/bubbletea/v2"

	"boutique/internal/client"
	"boutique/internal/tui/admin"
)

func main() {
	apiURL := os.Getenv("BOUTIQUE_API")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}
	if _, err := tea.NewProgram(admin.New(client.New(apiURL))).Run(); err != nil {
		log.Fatal(err)
	}
}
