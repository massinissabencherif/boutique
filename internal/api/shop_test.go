package api

import (
	"net/http"
	"testing"

	"boutique/internal/shop"
)

var validCard = shop.Card{Number: "4242 4242 4242 4242", Expiry: "12/27", CVC: "123"}

// seedProduct ajoute un produit directement dans la base.
func seedProduct(t *testing.T, srv *Server, name, category string, ht int64) shop.Product {
	t.Helper()
	p, err := srv.Store.CreateProduct(shop.ProductRequest{Name: name, Description: "description de " + name, Category: category, PriceHT: ht})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestShoppingFlow(t *testing.T) {
	ts, srv, fm := newTestAPI(t)
	souris := seedProduct(t, srv, "Souris", "Informatique", 1999)
	seedProduct(t, srv, "Clavier", "Informatique", 4999)
	token := signup(t, ts, fm, "bob@x.fr")

	var found []shop.Product
	if code := call(t, ts, "GET", "/products?category=Informatique&max_ttc=3000", token, nil, &found); code != http.StatusOK || len(found) != 1 || found[0].Ref != souris.Ref {
		t.Fatalf("recherche → %d %+v ; attendu [Souris]", code, found)
	}
	if code := call(t, ts, "GET", "/products", "", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("recherche sans jeton → %d ; attendu 401", code)
	}

	var cart shop.Cart
	if code := call(t, ts, "GET", "/cart", token, nil, &cart); code != http.StatusOK || cart.Ref != "" || cart.Items == nil {
		t.Errorf("panier initial → %d %+v ; attendu un panier vide (items = [])", code, cart)
	}
	call(t, ts, "POST", "/cart/items", token, shop.Line{ProductRef: souris.Ref, Quantity: 2}, &cart)
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 2 {
		t.Fatalf("après ajout : %+v ; attendu Souris ×2", cart)
	}
	call(t, ts, "PUT", "/cart/items/"+souris.Ref, token, shop.QuantityRequest{Quantity: 5}, &cart)
	if cart.Items[0].Quantity != 5 || cart.TotalTTC != 5*2399 {
		t.Fatalf("après modification : %+v ; attendu Souris ×5, total %d", cart, 5*2399)
	}
	call(t, ts, "PUT", "/cart/items/"+souris.Ref, token, shop.QuantityRequest{Quantity: 0}, &cart)
	if len(cart.Items) != 0 {
		t.Fatalf("après retrait : %+v ; attendu aucun article", cart)
	}

	call(t, ts, "POST", "/cart/items", token, shop.Line{ProductRef: souris.Ref, Quantity: 1}, nil)
	expired := validCard
	expired.Expiry = "10/26"
	if code := call(t, ts, "POST", "/cart/checkout", token, expired, nil); code != http.StatusBadRequest {
		t.Errorf("carte expirée → %d ; attendu 400", code)
	}

	var order shop.Order
	if code := call(t, ts, "POST", "/cart/checkout", token, validCard, &order); code != http.StatusCreated {
		t.Fatalf("checkout → %d ; attendu 201", code)
	}
	if order.Status != shop.StatusPaid || order.CardLast4 != "4242" || order.TotalTTC != 2399 {
		t.Errorf("commande %+v ; attendu payée, carte 4242, 23,99 €", order)
	}
	// Point de vigilance n°2
	if code := call(t, ts, "POST", "/cart/checkout", token, validCard, nil); code != http.StatusConflict {
		t.Errorf("2e checkout → %d ; attendu 409", code)
	}

	var orders []shop.Order
	if code := call(t, ts, "GET", "/orders", token, nil, &orders); code != http.StatusOK || len(orders) != 1 || orders[0].Ref != order.Ref {
		t.Errorf("GET /orders → %d %+v ; attendu la commande %s", code, orders, order.Ref)
	}
}

// Point de vigilance n°5 : une saisie numérique invalide donne 400, jamais 500.
func TestShopBadInputs(t *testing.T) {
	ts, srv, fm := newTestAPI(t)
	souris := seedProduct(t, srv, "Souris", "Informatique", 1999)
	token := signup(t, ts, fm, "bob@x.fr")
	call(t, ts, "POST", "/cart/items", token, shop.Line{ProductRef: souris.Ref, Quantity: 1}, nil)

	tests := []struct {
		name         string
		method, path string
		body         any
		want         int
	}{
		{"ajout quantité 0", "POST", "/cart/items", shop.Line{ProductRef: souris.Ref, Quantity: 0}, http.StatusBadRequest},
		{"ajout quantité négative", "POST", "/cart/items", shop.Line{ProductRef: souris.Ref, Quantity: -3}, http.StatusBadRequest},
		{"ajout produit inconnu", "POST", "/cart/items", shop.Line{ProductRef: "PDT-XXXXXX", Quantity: 1}, http.StatusNotFound},
		{"modification négative", "PUT", "/cart/items/" + souris.Ref, shop.QuantityRequest{Quantity: -1}, http.StatusBadRequest},
		{"modification produit absent", "PUT", "/cart/items/PDT-XXXXXX", shop.QuantityRequest{Quantity: 1}, http.StatusNotFound},
		{"prix TTC non numérique", "GET", "/products?min_ttc=abc", nil, http.StatusBadRequest},
		{"prix HT négatif", "GET", "/products?min_ht=-5", nil, http.StatusBadRequest},
		{"carte mal formée", "POST", "/cart/checkout", shop.Card{Number: "1234"}, http.StatusBadRequest},
		{"ajout quantité démesurée", "POST", "/cart/items", shop.Line{ProductRef: souris.Ref, Quantity: shop.MaxQuantity + 1}, http.StatusBadRequest},
		{"modification démesurée", "PUT", "/cart/items/" + souris.Ref, shop.QuantityRequest{Quantity: shop.MaxQuantity + 1}, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if code := call(t, ts, tt.method, tt.path, token, tt.body, nil); code != tt.want {
				t.Errorf("%s %s → %d ; attendu %d", tt.method, tt.path, code, tt.want)
			}
		})
	}
}

// Point de vigilance n°3 : un client ne peut ni voir ni payer la commande d'un autre.
func TestCannotPayOtherUsersOrder(t *testing.T) {
	ts, srv, fm := newTestAPI(t)
	souris := seedProduct(t, srv, "Souris", "Informatique", 1999)
	alice := signup(t, ts, fm, "alice@x.fr")
	bob := signup(t, ts, fm, "bob@x.fr")

	var me shop.User
	call(t, ts, "GET", "/me", alice, nil, &me)
	order, err := srv.Store.CreateOrder(me.ID, []shop.Line{{ProductRef: souris.Ref, Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}

	if code := call(t, ts, "POST", "/orders/"+order.Ref+"/pay", bob, validCard, nil); code != http.StatusNotFound {
		t.Errorf("Bob paie la commande d'Alice → %d ; attendu 404", code)
	}
	var paid shop.Order
	if code := call(t, ts, "POST", "/orders/"+order.Ref+"/pay", alice, validCard, &paid); code != http.StatusOK || paid.Status != shop.StatusPaid {
		t.Errorf("Alice paie sa commande → %d %+v ; attendu 200 payée", code, paid)
	}
	var orders []shop.Order
	if call(t, ts, "GET", "/orders", bob, nil, &orders); orders == nil || len(orders) != 0 {
		t.Errorf("commandes de Bob = %+v ; attendu []", orders)
	}
}
