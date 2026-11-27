package client

import (
	"errors"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"boutique/internal/api"
	"boutique/internal/shop"
	"boutique/internal/store"
)

// fakeMail garde le dernier email envoyé à chaque adresse.
type fakeMail struct {
	last map[string]string
}

func (f *fakeMail) Send(to, subject, body string) error {
	f.last[to] = body
	return nil
}

func (f *fakeMail) code(to string) string {
	return regexp.MustCompile(`\d{6}`).FindString(f.last[to])
}

// newTestServer démarre la vraie API sur une base neuve.
func newTestServer(t *testing.T) (*httptest.Server, *store.Store, *fakeMail) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	fm := &fakeMail{last: make(map[string]string)}
	srv := &api.Server{Store: st, Mail: fm, Now: time.Now}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, st, fm
}

func TestClientCustomerFlow(t *testing.T) {
	ts, st, fm := newTestServer(t)
	souris, _ := st.CreateProduct(shop.ProductRequest{Name: "Souris", Description: "sans fil", Category: "Informatique", PriceHT: 1999})
	c := New(ts.URL)

	if err := c.Register("bob@x.fr", "secret123"); err != nil {
		t.Fatalf("Register : %v", err)
	}
	if err := c.ResendConfirmation("bob@x.fr"); err != nil {
		t.Fatalf("ResendConfirmation : %v", err)
	}
	if err := c.Confirm("bob@x.fr", fm.code("bob@x.fr")); err != nil {
		t.Fatalf("Confirm : %v", err)
	}
	u, err := c.Login("bob@x.fr", "secret123")
	if err != nil || u.Email != "bob@x.fr" || c.Token == "" {
		t.Fatalf("Login = %+v, %v (jeton %q)", u, err, c.Token)
	}
	if me, err := c.Me(); err != nil || me.ID != u.ID {
		t.Errorf("Me = %+v, %v", me, err)
	}

	products, err := c.SearchProducts(shop.ProductFilter{Name: "sour", MaxTTC: 3000})
	if err != nil || len(products) != 1 {
		t.Fatalf("SearchProducts = %+v, %v ; attendu [Souris]", products, err)
	}
	if cart, err := c.AddToCart(souris.Ref, 2); err != nil || cart.TotalTTC != 2*2399 {
		t.Fatalf("AddToCart = %+v, %v", cart, err)
	}
	if cart, err := c.SetCartQuantity(souris.Ref, 1); err != nil || cart.TotalTTC != 2399 {
		t.Fatalf("SetCartQuantity = %+v, %v", cart, err)
	}
	if cart, err := c.Cart(); err != nil || len(cart.Items) != 1 {
		t.Fatalf("Cart = %+v, %v", cart, err)
	}
	order, err := c.Checkout(shop.Card{Number: "4242424242424242", Expiry: "12/40", CVC: "123"})
	if err != nil || order.Status != shop.StatusPaid {
		t.Fatalf("Checkout = %+v, %v", order, err)
	}

	pending, _ := st.CreateOrder(u.ID, []shop.Line{{ProductRef: souris.Ref, Quantity: 1}})
	if paid, err := c.PayOrder(pending.Ref, shop.Card{Number: "4242424242424242", Expiry: "12/40", CVC: "123"}); err != nil || paid.Status != shop.StatusPaid {
		t.Fatalf("PayOrder = %+v, %v", paid, err)
	}
	if orders, err := c.Orders(); err != nil || len(orders) != 2 {
		t.Errorf("Orders = %d commandes, %v ; attendu 2", len(orders), err)
	}

	if err := c.ForgotPassword("bob@x.fr"); err != nil {
		t.Fatalf("ForgotPassword : %v", err)
	}
	if err := c.ResetPassword("bob@x.fr", fm.code("bob@x.fr"), "nouveau123"); err != nil {
		t.Fatalf("ResetPassword : %v", err)
	}
	if _, err := c.Login("bob@x.fr", "nouveau123"); err != nil {
		t.Fatalf("Login après reset : %v", err)
	}
	if err := c.Logout(); err != nil || c.Token != "" {
		t.Errorf("Logout : %v (jeton %q)", err, c.Token)
	}
}

func TestClientAPIError(t *testing.T) {
	ts, _, _ := newTestServer(t)
	c := New(ts.URL)

	_, err := c.Login("bob@x.fr", "mauvais123")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("erreur %v ; attendu une *APIError", err)
	}
	if apiErr.Status != 401 || apiErr.Message != "email ou mot de passe incorrect" || err.Error() != apiErr.Message {
		t.Errorf("APIError = %+v ; attendu 401 « email ou mot de passe incorrect »", apiErr)
	}

	if _, err := New("http://127.0.0.1:1").Me(); err == nil {
		t.Error("serveur injoignable : aucune erreur")
	}
}

func TestClientAdmin(t *testing.T) {
	ts, st, _ := newTestServer(t)
	hash, _ := shop.HashPassword("admin1234")
	st.CreateUser("admin@x.fr", hash, shop.RoleAdmin, true)
	c := New(ts.URL)
	if _, err := c.Login("admin@x.fr", "admin1234"); err != nil {
		t.Fatal(err)
	}

	p, err := c.CreateProduct(shop.ProductRequest{Name: "Clavier", Category: "Informatique", PriceHT: 4999})
	if err != nil || p.PriceTTC != 5999 {
		t.Fatalf("CreateProduct = %+v, %v", p, err)
	}
	bob, err := c.CreateUser(shop.UserRequest{Email: "bob@x.fr", Password: "secret123", Role: shop.RoleCustomer})
	if err != nil {
		t.Fatalf("CreateUser : %v", err)
	}
	if bob, err = c.UpdateUser(bob.ID, shop.UserRequest{Email: "bob2@x.fr", Role: shop.RoleCustomer}); err != nil || bob.Email != "bob2@x.fr" {
		t.Fatalf("UpdateUser = %+v, %v", bob, err)
	}
	if err := c.ConfirmUser(bob.ID); err != nil {
		t.Fatalf("ConfirmUser : %v", err)
	}
	if users, err := c.Users(); err != nil || len(users) != 2 {
		t.Fatalf("Users = %+v, %v", users, err)
	}

	order, err := c.AdminCreateOrder(bob.ID, []shop.Line{{ProductRef: p.Ref, Quantity: 1}})
	if err != nil || order.Status != shop.StatusPending {
		t.Fatalf("AdminCreateOrder = %+v, %v", order, err)
	}
	if order, err = c.SetOrderStatus(order.Ref, shop.StatusCancelled, "erreur de saisie"); err != nil || order.CancelReason != "erreur de saisie" {
		t.Fatalf("SetOrderStatus = %+v, %v", order, err)
	}
	if orders, err := c.AdminOrders(shop.StatusCancelled); err != nil || len(orders) != 1 {
		t.Fatalf("AdminOrders = %+v, %v", orders, err)
	}
	if err := c.DeleteUser(bob.ID); err != nil {
		t.Fatalf("DeleteUser : %v", err)
	}
}
