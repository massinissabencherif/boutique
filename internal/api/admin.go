package api

import (
	"net/http"
	"strconv"
	"strings"

	"boutique/internal/shop"
	"boutique/internal/store"
)

var invalidStatus = shop.ValidationError{Field: "status", Message: "statut invalide"}

// --- Commandes ---

func (s *Server) adminListOrders(w http.ResponseWriter, r *http.Request, u shop.User) {
	status := shop.OrderStatus(r.URL.Query().Get("status"))
	if status != "" && !status.Valid() {
		fail(w, invalidStatus)
		return
	}
	orders, err := s.Store.Orders(status)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

// adminCreateOrder crée une commande « en attente » pour le compte d'un client.
func (s *Server) adminCreateOrder(w http.ResponseWriter, r *http.Request, u shop.User) {
	var req shop.CreateOrderRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	for _, line := range req.Items {
		if line.Quantity <= 0 || line.Quantity > shop.MaxQuantity {
			fail(w, invalidQuantity)
			return
		}
	}
	order, err := s.Store.CreateOrder(req.UserID, req.Items)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) adminSetOrderStatus(w http.ResponseWriter, r *http.Request, u shop.User) {
	var req shop.StatusRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	if !req.Status.Valid() {
		fail(w, invalidStatus)
		return
	}
	order, err := s.Store.SetOrderStatus(r.PathValue("ref"), req.Status, req.Reason)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

// --- Utilisateurs ---

func (s *Server) adminListUsers(w http.ResponseWriter, r *http.Request, u shop.User) {
	users, err := s.Store.ListUsers()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

// readUserRequest lit et vérifie un utilisateur à créer ou modifier.
// passwordRequired vaut false en modification : un mot de passe vide veut dire « inchangé ».
func readUserRequest(r *http.Request, passwordRequired bool) (shop.UserRequest, error) {
	var req shop.UserRequest
	if err := readJSON(r, &req); err != nil {
		return req, err
	}
	req.Email = shop.NormalizeEmail(req.Email)
	if err := shop.ValidateEmail(req.Email); err != nil {
		return req, err
	}
	if passwordRequired || req.Password != "" {
		if err := shop.ValidatePassword(req.Password); err != nil {
			return req, err
		}
	}
	if req.Role != shop.RoleCustomer && req.Role != shop.RoleAdmin {
		return req, shop.ValidationError{Field: "role", Message: "rôle invalide"}
	}
	return req, nil
}

// adminCreateUser crée un compte déjà confirmé.
func (s *Server) adminCreateUser(w http.ResponseWriter, r *http.Request, u shop.User) {
	req, err := readUserRequest(r, true)
	if err != nil {
		fail(w, err)
		return
	}
	hash, err := shop.HashPassword(req.Password)
	if err != nil {
		fail(w, err)
		return
	}
	created, err := s.Store.CreateUser(req.Email, hash, req.Role, true)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) adminUpdateUser(w http.ResponseWriter, r *http.Request, u shop.User) {
	id, err := pathID(r)
	if err != nil {
		fail(w, err)
		return
	}
	req, err := readUserRequest(r, false)
	if err != nil {
		fail(w, err)
		return
	}
	if id == u.ID && req.Role != shop.RoleAdmin {
		fail(w, shop.ValidationError{Field: "role", Message: "vous ne pouvez pas retirer votre propre rôle administrateur"})
		return
	}
	if err := s.Store.UpdateUser(id, req.Email, req.Role); err != nil {
		fail(w, err)
		return
	}
	if req.Password != "" {
		// Nouveau mot de passe : on ferme les sessions ouvertes avec l'ancien.
		hash, err := shop.HashPassword(req.Password)
		if err == nil {
			err = s.Store.SetPassword(id, hash)
		}
		if err == nil {
			err = s.Store.DeleteSessions(id)
		}
		if err != nil {
			fail(w, err)
			return
		}
	}
	updated, err := s.Store.UserByID(id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) adminConfirmUser(w http.ResponseWriter, r *http.Request, u shop.User) {
	id, err := pathID(r)
	if err == nil {
		err = s.Store.ConfirmUser(id)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) adminDeleteUser(w http.ResponseWriter, r *http.Request, u shop.User) {
	id, err := pathID(r)
	if err == nil && id == u.ID {
		err = shop.ValidationError{Field: "id", Message: "vous ne pouvez pas supprimer votre propre compte"}
	}
	if err == nil {
		err = s.Store.DeleteUser(id)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pathID lit l'{id} de l'URL. Un id illisible ne peut désigner aucun utilisateur : 404.
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, store.ErrNotFound
	}
	return id, nil
}

// --- Produits ---

func (s *Server) adminCreateProduct(w http.ResponseWriter, r *http.Request, u shop.User) {
	var req shop.ProductRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Category = strings.TrimSpace(req.Category)
	req.Description = strings.TrimSpace(req.Description)
	switch {
	case req.Name == "":
		fail(w, shop.ValidationError{Field: "name", Message: "le nom est obligatoire"})
		return
	case req.Category == "":
		fail(w, shop.ValidationError{Field: "category", Message: "la catégorie est obligatoire"})
		return
	case req.PriceHT < 0 || req.PriceHT > shop.MaxPrice:
		fail(w, shop.ValidationError{Field: "price", Message: "le prix doit être compris entre 0 et 1 000 000 €"})
		return
	}
	p, err := s.Store.CreateProduct(req)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}
