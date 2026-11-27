package store

import (
	"errors"
	"regexp"
	"testing"
)

func TestAddToCartAccumulates(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	souris := catalog["Souris"]
	u := newUser(t, s, "bob@x.fr")

	if err := s.AddToCart(u.ID, souris.Ref, 2); err != nil {
		t.Fatalf("AddToCart : %v", err)
	}
	if err := s.AddToCart(u.ID, souris.Ref, 1); err != nil {
		t.Fatalf("2e AddToCart : %v", err)
	}

	cart, err := s.Cart(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^BSK-[0-9A-Z]{6}$`).MatchString(cart.Ref) {
		t.Errorf("Ref = %q ; format inattendu", cart.Ref)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 3 || cart.Items[0].Product != souris {
		t.Fatalf("Items = %+v ; attendu 1 ligne Souris ×3", cart.Items)
	}
	if cart.TotalTTC != 3*2399 {
		t.Errorf("TotalTTC = %d ; attendu %d", cart.TotalTTC, 3*2399)
	}

	if err := s.AddToCart(u.ID, "PDT-XXXXXX", 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("produit inconnu : erreur %v ; attendu ErrNotFound", err)
	}

	other := newUser(t, s, "alice@x.fr")
	empty, err := s.Cart(other.ID)
	if err != nil || empty.Ref != "" || len(empty.Items) != 0 || empty.TotalTTC != 0 {
		t.Errorf("panier d'un autre utilisateur = %+v, %v ; attendu vide", empty, err)
	}
}

func TestSetCartQuantity(t *testing.T) {
	s := newTestStore(t)
	catalog := seedCatalog(t, s)
	u := newUser(t, s, "bob@x.fr")
	s.AddToCart(u.ID, catalog["Souris"].Ref, 1)

	if err := s.SetCartQuantity(u.ID, catalog["Souris"].Ref, 5); err != nil {
		t.Fatalf("SetCartQuantity(5) : %v", err)
	}
	if cart, _ := s.Cart(u.ID); cart.Items[0].Quantity != 5 {
		t.Errorf("quantité %d ; attendu 5", cart.Items[0].Quantity)
	}

	if err := s.SetCartQuantity(u.ID, catalog["Clavier"].Ref, 2); !errors.Is(err, ErrNotFound) {
		t.Errorf("produit absent du panier : erreur %v ; attendu ErrNotFound", err)
	}

	if err := s.SetCartQuantity(u.ID, catalog["Souris"].Ref, 0); err != nil {
		t.Fatalf("SetCartQuantity(0) : %v", err)
	}
	if cart, _ := s.Cart(u.ID); len(cart.Items) != 0 || cart.TotalTTC != 0 {
		t.Errorf("panier après retrait = %+v ; attendu sans article", cart)
	}

	noCart := newUser(t, s, "alice@x.fr")
	if err := s.SetCartQuantity(noCart.ID, catalog["Souris"].Ref, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("sans panier : erreur %v ; attendu ErrNotFound", err)
	}
}
