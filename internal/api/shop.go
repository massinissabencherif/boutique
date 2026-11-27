package api

import (
	"net/http"
	"net/url"
	"strconv"

	"boutique/internal/shop"
)

// searchProducts lit les filtres dans l'URL : /products?name=…&category=…&min_ttc=2000
func (s *Server) searchProducts(w http.ResponseWriter, r *http.Request, u shop.User) {
	q := r.URL.Query()
	f := shop.ProductFilter{
		Name:        q.Get("name"),
		Description: q.Get("description"),
		Category:    q.Get("category"),
	}
	// Chaque prix est lu dans le champ du filtre qui lui correspond.
	prices := []struct {
		key  string
		dest *int64
	}{
		{"min_ht", &f.MinHT}, {"max_ht", &f.MaxHT}, {"min_ttc", &f.MinTTC}, {"max_ttc", &f.MaxTTC},
	}
	for _, p := range prices {
		cents, err := parseCents(q, p.key)
		if err != nil {
			fail(w, err)
			return
		}
		*p.dest = cents
	}

	products, err := s.Store.SearchProducts(f)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, products)
}

// parseCents lit un prix en centimes ; absent → 0 (filtre ignoré).
func parseCents(q url.Values, key string) (int64, error) {
	v := q.Get(key)
	if v == "" {
		return 0, nil
	}
	cents, err := strconv.ParseInt(v, 10, 64)
	if err != nil || cents < 0 {
		return 0, shop.ValidationError{Field: "price", Message: "filtre de prix invalide"}
	}
	return cents, nil
}

var invalidQuantity = shop.ValidationError{Field: "quantity", Message: "quantité invalide (entre 1 et 999)"}

func (s *Server) getCart(w http.ResponseWriter, r *http.Request, u shop.User) {
	s.writeCart(w, u)
}

// addToCart ajoute une quantité (strictement positive) d'un produit.
func (s *Server) addToCart(w http.ResponseWriter, r *http.Request, u shop.User) {
	var req shop.Line
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	if req.Quantity <= 0 || req.Quantity > shop.MaxQuantity {
		fail(w, invalidQuantity)
		return
	}
	if err := s.Store.AddToCart(u.ID, req.ProductRef, req.Quantity); err != nil {
		fail(w, err)
		return
	}
	s.writeCart(w, u)
}

// setCartQuantity fixe la quantité d'un produit du panier ; 0 le retire.
func (s *Server) setCartQuantity(w http.ResponseWriter, r *http.Request, u shop.User) {
	var req shop.QuantityRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	if req.Quantity < 0 || req.Quantity > shop.MaxQuantity {
		fail(w, invalidQuantity)
		return
	}
	if err := s.Store.SetCartQuantity(u.ID, r.PathValue("ref"), req.Quantity); err != nil {
		fail(w, err)
		return
	}
	s.writeCart(w, u)
}

// writeCart renvoie le panier à jour : après chaque modification, le client affiche ce que dit le serveur.
func (s *Server) writeCart(w http.ResponseWriter, u shop.User) {
	cart, err := s.Store.Cart(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

// readCard lit et vérifie la carte envoyée pour un paiement.
func (s *Server) readCard(r *http.Request) (shop.Card, error) {
	var card shop.Card
	if err := readJSON(r, &card); err != nil {
		return card, err
	}
	return card, shop.ValidateCard(card, s.Now())
}

// checkout paie le panier : la commande est créée directement « payé ».
func (s *Server) checkout(w http.ResponseWriter, r *http.Request, u shop.User) {
	card, err := s.readCard(r)
	if err != nil {
		fail(w, err)
		return
	}
	order, err := s.Store.Checkout(u.ID, shop.Last4(card.Number))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) listOrders(w http.ResponseWriter, r *http.Request, u shop.User) {
	orders, err := s.Store.UserOrders(u.ID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

// payOrder paie une commande « en attente » créée par un administrateur.
func (s *Server) payOrder(w http.ResponseWriter, r *http.Request, u shop.User) {
	card, err := s.readCard(r)
	if err != nil {
		fail(w, err)
		return
	}
	order, err := s.Store.PayOrder(u.ID, r.PathValue("ref"), shop.Last4(card.Number))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
