// Commande server : lance l'API HTTP de la boutique et ses deux accès SSH (client et administration).
//
//	go run ./cmd/server                                      démarre les serveurs
//	go run ./cmd/server create-admin <email> <mot-de-passe>  crée un administrateur
//
// Configuration par variables d'environnement :
//
//	BOUTIQUE_ADDR        adresse d'écoute de l'API (défaut :8080)
//	BOUTIQUE_DB          fichier SQLite (défaut boutique.db)
//	BOUTIQUE_SMTP        serveur SMTP hôte:port ; vide = emails affichés dans les logs
//	BOUTIQUE_SSH_CLIENT  adresse SSH de l'interface client (défaut :2222)
//	BOUTIQUE_SSH_ADMIN   adresse SSH de l'interface d'administration (défaut :2223)
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"boutique/internal/api"
	"boutique/internal/client"
	"boutique/internal/mail"
	"boutique/internal/shop"
	"boutique/internal/store"
	"boutique/internal/tui/admin"
	"boutique/internal/tui/customer"
)

func main() {
	addr := env("BOUTIQUE_ADDR", ":8080")

	st, err := store.Open(env("BOUTIQUE_DB", "boutique.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	if len(os.Args) > 1 && os.Args[1] == "create-admin" {
		if err := createAdmin(st, os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		fmt.Println("admin créé")
		return
	}

	srv := &api.Server{Store: st, Mail: newMailer(), Now: time.Now}
	httpServer := &http.Server{
		Addr:         addr,
		Handler:      srv.Handler(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
	// Les interfaces SSH passent par l'API, exactement comme les interfaces lancées en local.
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		log.Fatalf("BOUTIQUE_ADDR invalide : %v", err)
	}
	apiURL := "http://localhost:" + port
	startSSH("client", env("BOUTIQUE_SSH_CLIENT", ":2222"), func() tea.Model { return customer.New(client.New(apiURL)) })
	startSSH("admin", env("BOUTIQUE_SSH_ADMIN", ":2223"), func() tea.Model { return admin.New(client.New(apiURL)) })

	log.Printf("API démarrée sur %s", addr)
	log.Fatal(httpServer.ListenAndServe())
}

// startSSH lance un serveur SSH dans une goroutine : le main est déjà occupé par l'API.
func startSSH(name, addr string, newModel func() tea.Model) {
	srv, err := newSSHServer(addr, newModel)
	if err != nil {
		log.Fatalf("SSH %s : %v", name, err)
	}
	go func() {
		log.Printf("SSH %s démarré sur %s", name, addr)
		log.Fatal(srv.ListenAndServe())
	}()
}

// createAdmin crée un compte administrateur, déjà confirmé.
func createAdmin(st *store.Store, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage : server create-admin <email> <mot-de-passe>")
	}
	email := shop.NormalizeEmail(args[0])
	if err := shop.ValidateEmail(email); err != nil {
		return err
	}
	if err := shop.ValidatePassword(args[1]); err != nil {
		return err
	}
	hash, err := shop.HashPassword(args[1])
	if err != nil {
		return err
	}
	_, err = st.CreateUser(email, hash, shop.RoleAdmin, true)
	return err
}

// newMailer choisit comment envoyer les emails : par SMTP si BOUTIQUE_SMTP est renseigné, sinon dans les logs.
func newMailer() api.Mailer {
	if addr := os.Getenv("BOUTIQUE_SMTP"); addr != "" {
		return mail.SMTP{Addr: addr, From: "boutique@localhost"}
	}
	return mail.Log{}
}

// env lit une variable d'environnement, avec une valeur par défaut.
func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
