package store

import (
	"errors"
	"regexp"
	"testing"

	"boutique/internal/shop"
)

func TestCheckout(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	u := newUser(t, s, "bob@x.fr")
	s.AddToCart(u.ID, catalog["Souris"].Ref, 2)
	s.AddToCart(u.ID, catalog["Clavier"].Ref, 1)
	cart, _ := s.Cart(u.ID)

	order, err := s.Checkout(u.ID, "4242")
	if err != nil {
		t.Fatalf("Checkout : %v", err)
	}
	if !regexp.MustCompile(`^CMD-[0-9A-Z]{6}$`).MatchString(order.Ref) {
		t.Errorf("Ref = %q ; format inattendu", order.Ref)
	}
	if order.Status != shop.StatusPaid || order.CardLast4 != "4242" || order.CartRef != cart.Ref {
		t.Errorf("commande = %+v ; attendu payée, carte 4242, panier %s", order, cart.Ref)
	}
	if order.UserID != u.ID || order.UserEmail != "bob@x.fr" || order.CreatedAt.IsZero() {
		t.Errorf("commande = %+v ; attendu le client bob@x.fr et une date", order)
	}
	if len(order.Items) != 2 || order.TotalTTC != 2*2399+5999 {
		t.Errorf("articles %+v, total %d ; attendu 2 lignes et %d", order.Items, order.TotalTTC, 2*2399+5999)
	}
	if after, _ := s.Cart(u.ID); after.Ref != "" {
		t.Errorf("le panier existe encore après paiement : %+v", after)
	}

	// Point de vigilance n°2 : un deuxième paiement (double Entrée) ne crée pas de deuxième commande.
	if _, err := s.Checkout(u.ID, "4242"); !errors.Is(err, ErrEmptyCart) {
		t.Errorf("2e Checkout : erreur %v ; attendu ErrEmptyCart", err)
	}
	if orders, _ := s.UserOrders(u.ID); len(orders) != 1 {
		t.Errorf("%d commandes ; attendu 1", len(orders))
	}

	// Un nouvel ajout crée un nouveau panier, avec une nouvelle référence.
	s.AddToCart(u.ID, catalog["Café"].Ref, 1)
	if next, _ := s.Cart(u.ID); next.Ref == "" || next.Ref == cart.Ref {
		t.Errorf("nouveau panier %q ; attendu une référence différente de %q", next.Ref, cart.Ref)
	}
}

func TestCheckoutEmptiedCart(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	u := newUser(t, s, "bob@x.fr")
	s.AddToCart(u.ID, catalog["Souris"].Ref, 1)
	s.SetCartQuantity(u.ID, catalog["Souris"].Ref, 0) // le panier existe mais n'a plus d'article

	if _, err := s.Checkout(u.ID, "4242"); !errors.Is(err, ErrEmptyCart) {
		t.Errorf("erreur %v ; attendu ErrEmptyCart", err)
	}
}

func TestCreateOrderAndPay(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	souris := catalog["Souris"].Ref
	u := newUser(t, s, "bob@x.fr")
	other := newUser(t, s, "alice@x.fr")

	order, err := s.CreateOrder(u.ID, []shop.Line{{ProductRef: souris, Quantity: 1}, {ProductRef: souris, Quantity: 2}})
	if err != nil {
		t.Fatalf("CreateOrder : %v", err)
	}
	if order.Status != shop.StatusPending || order.CartRef != "" || len(order.Items) != 1 || order.Items[0].Quantity != 3 {
		t.Fatalf("commande = %+v ; attendu en attente, 1 ligne Souris ×3", order)
	}

	tests := []struct {
		name  string
		lines []shop.Line
		user  int64
		want  error
	}{
		{"sans produit", nil, u.ID, ErrNoItems},
		{"utilisateur inconnu", []shop.Line{{ProductRef: souris, Quantity: 1}}, 999, ErrNotFound},
		{"produit inconnu", []shop.Line{{ProductRef: "PDT-XXXXXX", Quantity: 1}}, u.ID, ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.CreateOrder(tt.user, tt.lines); !errors.Is(err, tt.want) {
				t.Errorf("erreur %v ; attendu %v", err, tt.want)
			}
		})
	}

	// Point de vigilance n°3 : on ne paie pas la commande d'un autre.
	if _, err := s.PayOrder(other.ID, order.Ref, "1111"); !errors.Is(err, ErrNotFound) {
		t.Errorf("paiement par un autre client : erreur %v ; attendu ErrNotFound", err)
	}
	paid, err := s.PayOrder(u.ID, order.Ref, "4242")
	if err != nil || paid.Status != shop.StatusPaid || paid.CardLast4 != "4242" {
		t.Fatalf("PayOrder = %+v, %v ; attendu payée avec la carte 4242", paid, err)
	}
	if _, err := s.PayOrder(u.ID, order.Ref, "4242"); !errors.Is(err, ErrBadTransition) {
		t.Errorf("2e paiement : erreur %v ; attendu ErrBadTransition", err)
	}
}

func TestSetOrderStatus(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	u := newUser(t, s, "bob@x.fr")
	s.AddToCart(u.ID, catalog["Souris"].Ref, 1)
	order, _ := s.Checkout(u.ID, "4242")

	if _, err := s.SetOrderStatus(order.Ref, shop.StatusDelivered, ""); !errors.Is(err, ErrBadTransition) {
		t.Errorf("payé → livré : erreur %v ; attendu ErrBadTransition", err)
	}
	if _, err := s.SetOrderStatus(order.Ref, shop.StatusCancelled, "  "); !errors.Is(err, ErrReasonRequired) {
		t.Errorf("annulation sans raison : erreur %v ; attendu ErrReasonRequired", err)
	}
	if _, err := s.SetOrderStatus("CMD-XXXXXX", shop.StatusShipping, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("commande inconnue : erreur %v ; attendu ErrNotFound", err)
	}

	cancelled, err := s.SetOrderStatus(order.Ref, shop.StatusCancelled, "rupture")
	if err != nil || cancelled.Status != shop.StatusCancelled || cancelled.CancelReason != "rupture" {
		t.Fatalf("annulation = %+v, %v ; attendu annulée pour « rupture »", cancelled, err)
	}

	list, err := s.Orders(shop.StatusCancelled)
	if err != nil || len(list) != 1 || list[0].UserEmail != "bob@x.fr" || len(list[0].Items) != 1 {
		t.Errorf("Orders(cancelled) = %+v, %v ; attendu 1 commande de bob@x.fr avec ses articles", list, err)
	}
	if list, _ := s.Orders(shop.StatusPaid); len(list) != 0 {
		t.Errorf("Orders(paid) = %d commandes ; attendu 0", len(list))
	}
	if list, _ := s.Orders(""); len(list) != 1 {
		t.Errorf("Orders(\"\") = %d commandes ; attendu 1", len(list))
	}
}

func TestUserOrdersNewestFirst(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	u := newUser(t, s, "bob@x.fr")
	first, _ := s.CreateOrder(u.ID, []shop.Line{{ProductRef: catalog["Café"].Ref, Quantity: 1}})
	second, _ := s.CreateOrder(u.ID, []shop.Line{{ProductRef: catalog["Souris"].Ref, Quantity: 1}})

	orders, err := s.UserOrders(u.ID)
	if err != nil || len(orders) != 2 || orders[0].Ref != second.Ref || orders[1].Ref != first.Ref {
		t.Errorf("UserOrders = %+v, %v ; attendu [%s, %s]", orders, err, second.Ref, first.Ref)
	}
}

func TestDeleteUserKeepsOrders(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	u := newUser(t, s, "bob@x.fr")
	s.AddToCart(u.ID, catalog["Souris"].Ref, 1)
	order, _ := s.Checkout(u.ID, "4242")

	if err := s.DeleteUser(u.ID); err != nil {
		t.Fatalf("DeleteUser : %v", err)
	}
	orders, err := s.Orders("")
	if err != nil || len(orders) != 1 {
		t.Fatalf("Orders = %+v, %v ; attendu la commande conservée", orders, err)
	}
	if orders[0].Ref != order.Ref || orders[0].UserEmail != "bob@x.fr" || orders[0].UserID != 0 {
		t.Errorf("commande = %+v ; attendu email bob@x.fr conservé et UserID 0", orders[0])
	}
}
