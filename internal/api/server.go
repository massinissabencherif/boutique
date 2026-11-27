// Package api expose la boutique en HTTP/JSON avec la seule bibliothèque standard (net/http).
//
// Chaque route est une méthode de Server. Les routes protégées passent par auth
// (utilisateur connecté) ou admin (administrateur), qui fournissent l'utilisateur au handler.
package api

import (
	"net/http"
	"time"

	"boutique/internal/store"
)

const (
	codeTTL    = 15 * time.Minute // durée de validité d'un code envoyé par email
	sessionTTL = 24 * time.Hour   // durée d'une session
)

// Mailer envoie un email. L'interface est déclarée ici, chez celui qui s'en sert :
// mail.SMTP, mail.Log et le faux mailer des tests la satisfont sans le savoir.
type Mailer interface {
	Send(to, subject, body string) error
}

// Server regroupe ce dont les handlers ont besoin.
// Now donne l'heure : les tests la remplacent pour simuler l'expiration d'un code.
type Server struct {
	Store *store.Store
	Mail  Mailer
	Now   func() time.Time
}

// Handler renvoie le routeur de l'API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Authentification (publique, sauf logout et me)
	mux.HandleFunc("POST /auth/register", s.register)
	mux.HandleFunc("POST /auth/confirm", s.confirm)
	mux.HandleFunc("POST /auth/resend-confirmation", s.resendConfirmation)
	mux.HandleFunc("POST /auth/login", s.login)
	mux.HandleFunc("POST /auth/forgot-password", s.forgotPassword)
	mux.HandleFunc("POST /auth/reset-password", s.resetPassword)
	mux.HandleFunc("POST /auth/logout", s.auth(s.logout))
	mux.HandleFunc("GET /me", s.auth(s.me))

	// Boutique (client connecté)
	mux.HandleFunc("GET /products", s.auth(s.searchProducts))
	mux.HandleFunc("GET /cart", s.auth(s.getCart))
	mux.HandleFunc("POST /cart/items", s.auth(s.addToCart))
	mux.HandleFunc("PUT /cart/items/{ref}", s.auth(s.setCartQuantity))
	mux.HandleFunc("POST /cart/checkout", s.auth(s.checkout))
	mux.HandleFunc("GET /orders", s.auth(s.listOrders))
	mux.HandleFunc("POST /orders/{ref}/pay", s.auth(s.payOrder))

	return mux
}
