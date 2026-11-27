// Commande server : lance l'API HTTP de la boutique.
//
//	go run ./cmd/server                                   démarre le serveur
//	go run ./cmd/server create-admin <email> <mot-de-passe>  crée un administrateur
//
// Configuration par variables d'environnement :
//
//	BOUTIQUE_ADDR  adresse d'écoute de l'API (défaut :8080)
//	BOUTIQUE_DB    fichier SQLite (défaut boutique.db)
//	BOUTIQUE_SMTP  serveur SMTP hôte:port ; vide = emails affichés dans les logs
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"boutique/internal/api"
	"boutique/internal/mail"
	"boutique/internal/shop"
	"boutique/internal/store"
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
	log.Printf("API démarrée sur %s", addr)
	log.Fatal(httpServer.ListenAndServe())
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
