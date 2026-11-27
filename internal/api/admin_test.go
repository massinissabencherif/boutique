package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"boutique/internal/shop"
)

// adminToken crée un administrateur directement en base et renvoie son jeton.
func adminToken(t *testing.T, ts *httptest.Server, srv *Server) string {
	t.Helper()
	hash, _ := shop.HashPassword("admin1234")
	if _, err := srv.Store.CreateUser("admin@x.fr", hash, shop.RoleAdmin, true); err != nil {
		t.Fatal(err)
	}
	return login(t, ts, "admin@x.fr", "admin1234")
}

// userID renvoie l'id de l'utilisateur connecté avec ce jeton.
func userID(t *testing.T, ts *httptest.Server, token string) int64 {
	t.Helper()
	var me shop.User
	call(t, ts, "GET", "/me", token, nil, &me)
	return me.ID
}

func TestAdminForbiddenForCustomer(t *testing.T) {
	ts, _, fm := newTestAPI(t)
	customer := signup(t, ts, fm, "bob@x.fr")
	if code := call(t, ts, "GET", "/admin/users", customer, nil, nil); code != http.StatusForbidden {
		t.Errorf("client sur /admin/users → %d ; attendu 403", code)
	}
	if code := call(t, ts, "GET", "/admin/users", "", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("sans jeton sur /admin/users → %d ; attendu 401", code)
	}
}

func TestAdminUsers(t *testing.T) {
	ts, srv, _ := newTestAPI(t)
	admin := adminToken(t, ts, srv)

	var carole shop.User
	req := shop.UserRequest{Email: "Carole@x.fr", Password: "secret123", Role: shop.RoleCustomer}
	if code := call(t, ts, "POST", "/admin/users", admin, req, &carole); code != http.StatusCreated || !carole.Confirmed || carole.Email != "carole@x.fr" {
		t.Fatalf("création → %d %+v ; attendu 201, carole@x.fr confirmée", code, carole)
	}
	login(t, ts, "carole@x.fr", "secret123")

	invalid := []struct {
		name string
		req  shop.UserRequest
		want int
	}{
		{"email invalide", shop.UserRequest{Email: "carole", Password: "secret123", Role: shop.RoleCustomer}, http.StatusBadRequest},
		{"mot de passe court", shop.UserRequest{Email: "d@x.fr", Password: "court", Role: shop.RoleCustomer}, http.StatusBadRequest},
		{"rôle inconnu", shop.UserRequest{Email: "d@x.fr", Password: "secret123", Role: "chef"}, http.StatusBadRequest},
		{"email pris", shop.UserRequest{Email: "carole@x.fr", Password: "secret123", Role: shop.RoleCustomer}, http.StatusConflict},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			if code := call(t, ts, "POST", "/admin/users", admin, tt.req, nil); code != tt.want {
				t.Errorf("création → %d ; attendu %d", code, tt.want)
			}
		})
	}

	path := fmt.Sprintf("/admin/users/%d", carole.ID)
	var updated shop.User
	edit := shop.UserRequest{Email: "carole2@x.fr", Role: shop.RoleAdmin} // mot de passe vide = inchangé
	if code := call(t, ts, "PUT", path, admin, edit, &updated); code != http.StatusOK || updated.Email != "carole2@x.fr" || updated.Role != shop.RoleAdmin {
		t.Fatalf("modification → %d %+v ; attendu carole2@x.fr admin", code, updated)
	}
	login(t, ts, "carole2@x.fr", "secret123")

	oldSession := login(t, ts, "carole2@x.fr", "secret123")
	edit.Password = "nouveau123"
	call(t, ts, "PUT", path, admin, edit, nil)
	login(t, ts, "carole2@x.fr", "nouveau123")
	if code := call(t, ts, "GET", "/me", oldSession, nil, nil); code != http.StatusUnauthorized {
		t.Errorf("session après changement de mot de passe → %d ; attendu 401", code)
	}
	if code := call(t, ts, "PUT", "/admin/users/999", admin, edit, nil); code != http.StatusNotFound {
		t.Errorf("modification d'un inconnu → %d ; attendu 404", code)
	}

	// Confirmation d'un compte inscrit mais pas encore confirmé.
	call(t, ts, "POST", "/auth/register", "", shop.Credentials{Email: "dan@x.fr", Password: "secret123"}, nil)
	var users []shop.User
	call(t, ts, "GET", "/admin/users", admin, nil, &users)
	if len(users) != 3 {
		t.Fatalf("%d utilisateurs ; attendu 3", len(users))
	}
	dan := users[2]
	if code := call(t, ts, "POST", fmt.Sprintf("/admin/users/%d/confirm", dan.ID), admin, nil, nil); code != http.StatusNoContent {
		t.Fatalf("confirmation → %d ; attendu 204", code)
	}
	login(t, ts, "dan@x.fr", "secret123")

	if code := call(t, ts, "DELETE", fmt.Sprintf("/admin/users/%d", dan.ID), admin, nil, nil); code != http.StatusNoContent {
		t.Errorf("suppression → %d ; attendu 204", code)
	}
	if code := call(t, ts, "DELETE", "/admin/users/abc", admin, nil, nil); code != http.StatusNotFound {
		t.Errorf("id non numérique → %d ; attendu 404", code)
	}
}

func TestAdminProducts(t *testing.T) {
	ts, srv, _ := newTestAPI(t)
	admin := adminToken(t, ts, srv)

	var p shop.Product
	req := shop.ProductRequest{Name: "Clavier", Description: "mécanique", Category: "Informatique", PriceHT: 4999}
	if code := call(t, ts, "POST", "/admin/products", admin, req, &p); code != http.StatusCreated {
		t.Fatalf("création → %d ; attendu 201", code)
	}
	if !regexp.MustCompile(`^PDT-[0-9A-Z]{6}$`).MatchString(p.Ref) || p.PriceTTC != 5999 {
		t.Errorf("produit %+v ; attendu une référence PDT- et 5999 TTC", p)
	}

	invalid := []struct {
		name string
		req  shop.ProductRequest
	}{
		{"sans nom", shop.ProductRequest{Name: " ", Category: "Informatique", PriceHT: 100}},
		{"sans catégorie", shop.ProductRequest{Name: "Écran", PriceHT: 100}},
		{"prix négatif", shop.ProductRequest{Name: "Écran", Category: "Informatique", PriceHT: -1}},
		{"prix démesuré", shop.ProductRequest{Name: "Écran", Category: "Informatique", PriceHT: shop.MaxPrice + 1}},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			if code := call(t, ts, "POST", "/admin/products", admin, tt.req, nil); code != http.StatusBadRequest {
				t.Errorf("création → %d ; attendu 400", code)
			}
		})
	}
}

func TestAdminOrders(t *testing.T) {
	ts, srv, fm := newTestAPI(t)
	admin := adminToken(t, ts, srv)
	clavier := seedProduct(t, srv, "Clavier", "Informatique", 4999)
	bob := signup(t, ts, fm, "bob@x.fr")
	bobID := userID(t, ts, bob)

	var order shop.Order
	create := shop.CreateOrderRequest{UserID: bobID, Items: []shop.Line{{ProductRef: clavier.Ref, Quantity: 2}}}
	if code := call(t, ts, "POST", "/admin/orders", admin, create, &order); code != http.StatusCreated || order.Status != shop.StatusPending {
		t.Fatalf("création → %d %+v ; attendu 201 en attente", code, order)
	}
	var bobOrders []shop.Order
	call(t, ts, "GET", "/orders", bob, nil, &bobOrders)
	if len(bobOrders) != 1 || bobOrders[0].Ref != order.Ref {
		t.Errorf("le client ne voit pas sa commande : %+v", bobOrders)
	}

	badCreates := []struct {
		name string
		req  shop.CreateOrderRequest
		want int
	}{
		{"sans produit", shop.CreateOrderRequest{UserID: bobID}, http.StatusBadRequest},
		{"quantité nulle", shop.CreateOrderRequest{UserID: bobID, Items: []shop.Line{{ProductRef: clavier.Ref, Quantity: 0}}}, http.StatusBadRequest},
		{"quantité démesurée", shop.CreateOrderRequest{UserID: bobID, Items: []shop.Line{{ProductRef: clavier.Ref, Quantity: shop.MaxQuantity + 1}}}, http.StatusBadRequest},
		{"client inconnu", shop.CreateOrderRequest{UserID: 999, Items: []shop.Line{{ProductRef: clavier.Ref, Quantity: 1}}}, http.StatusNotFound},
	}
	for _, tt := range badCreates {
		t.Run(tt.name, func(t *testing.T) {
			if code := call(t, ts, "POST", "/admin/orders", admin, tt.req, nil); code != tt.want {
				t.Errorf("création → %d ; attendu %d", code, tt.want)
			}
		})
	}

	path := "/admin/orders/" + order.Ref + "/status"
	transitions := []struct {
		name string
		req  shop.StatusRequest
		want int
	}{
		{"en attente → livraison interdit", shop.StatusRequest{Status: shop.StatusShipping}, http.StatusConflict},
		{"annulation sans raison", shop.StatusRequest{Status: shop.StatusCancelled}, http.StatusBadRequest},
		{"statut inconnu", shop.StatusRequest{Status: "foo"}, http.StatusBadRequest},
		{"en attente → payé", shop.StatusRequest{Status: shop.StatusPaid}, http.StatusOK},
	}
	for _, tt := range transitions {
		t.Run(tt.name, func(t *testing.T) {
			if code := call(t, ts, "PUT", path, admin, tt.req, nil); code != tt.want {
				t.Errorf("changement de statut → %d ; attendu %d", code, tt.want)
			}
		})
	}

	var paid []shop.Order
	call(t, ts, "GET", "/admin/orders?status=paid", admin, nil, &paid)
	if len(paid) != 1 || paid[0].UserEmail != "bob@x.fr" {
		t.Errorf("commandes payées = %+v ; attendu 1 commande de bob@x.fr", paid)
	}
	if code := call(t, ts, "GET", "/admin/orders?status=foo", admin, nil, nil); code != http.StatusBadRequest {
		t.Errorf("filtre de statut inconnu → %d ; attendu 400", code)
	}

	// Supprimer un client ne supprime pas ses commandes.
	if code := call(t, ts, "DELETE", fmt.Sprintf("/admin/users/%d", bobID), admin, nil, nil); code != http.StatusNoContent {
		t.Fatalf("suppression du client → %d ; attendu 204", code)
	}
	var all []shop.Order
	call(t, ts, "GET", "/admin/orders", admin, nil, &all)
	if len(all) != 1 || all[0].UserEmail != "bob@x.fr" {
		t.Errorf("commandes après suppression = %+v ; attendu la commande de bob@x.fr conservée", all)
	}
}

func TestAdminCannotLockHimselfOut(t *testing.T) {
	ts, srv, _ := newTestAPI(t)
	admin := adminToken(t, ts, srv)
	self := fmt.Sprintf("/admin/users/%d", userID(t, ts, admin))

	if code := call(t, ts, "DELETE", self, admin, nil, nil); code != http.StatusBadRequest {
		t.Errorf("suppression de son propre compte → %d ; attendu 400", code)
	}
	demote := shop.UserRequest{Email: "admin@x.fr", Role: shop.RoleCustomer}
	if code := call(t, ts, "PUT", self, admin, demote, nil); code != http.StatusBadRequest {
		t.Errorf("retrait de son propre rôle admin → %d ; attendu 400", code)
	}
	if code := call(t, ts, "GET", "/admin/users", admin, nil, nil); code != http.StatusOK {
		t.Errorf("l'admin a perdu son accès : %d", code)
	}
}
