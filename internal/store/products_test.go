package store

import (
	"errors"
	"regexp"
	"testing"

	"boutique/internal/shop"
)

// seedCatalog crée trois produits de test et les renvoie par nom.
func seedCatalog(t *testing.T, s *Store) map[string]shop.Product {
	t.Helper()
	requests := []shop.ProductRequest{
		{Name: "Clavier", Description: "clavier mécanique", Category: "Informatique", PriceHT: 4999},
		{Name: "Souris", Description: "sans fil", Category: "Informatique", PriceHT: 1999},
		{Name: "Café", Description: "grains", Category: "Épicerie", PriceHT: 899},
	}
	products := make(map[string]shop.Product)
	for _, req := range requests {
		p, err := s.CreateProduct(req)
		if err != nil {
			t.Fatalf("CreateProduct(%s) : %v", req.Name, err)
		}
		products[p.Name] = p
	}
	return products
}

func TestCreateProduct(t *testing.T) {
	s := newTestStore(t)
	p := seedCatalog(t, s)["Clavier"]

	if !regexp.MustCompile(`^PDT-[0-9A-Z]{6}$`).MatchString(p.Ref) {
		t.Errorf("Ref = %q ; format inattendu", p.Ref)
	}
	if p.PriceHT != 4999 || p.PriceTTC != 5999 {
		t.Errorf("prix = %d HT / %d TTC ; attendu 4999 / 5999", p.PriceHT, p.PriceTTC)
	}
	got, err := s.ProductByRef(p.Ref)
	if err != nil || got != p {
		t.Errorf("ProductByRef = %+v, %v ; attendu %+v", got, err, p)
	}
}

func TestProductByRefNotFound(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.ProductByRef("PDT-XXXXXX"); !errors.Is(err, ErrNotFound) {
		t.Errorf("erreur %v ; attendu ErrNotFound", err)
	}
}

func TestSearchProducts(t *testing.T) {
	s := newTestStore(t)
	seedCatalog(t, s)

	tests := []struct {
		name   string
		filter shop.ProductFilter
		want   []string
	}{
		{"sans filtre", shop.ProductFilter{}, []string{"Café", "Clavier", "Souris"}},
		{"nom sans tenir compte de la casse", shop.ProductFilter{Name: "CLAV"}, []string{"Clavier"}},
		{"description", shop.ProductFilter{Description: "fil"}, []string{"Souris"}},
		{"catégorie", shop.ProductFilter{Category: "Informatique"}, []string{"Clavier", "Souris"}},
		{"prix HT max", shop.ProductFilter{MaxHT: 2000}, []string{"Café", "Souris"}},
		{"prix HT min", shop.ProductFilter{MinHT: 2000}, []string{"Clavier"}},
		{"prix TTC min (la souris fait 23,99 € TTC)", shop.ProductFilter{MinTTC: 2400}, []string{"Clavier"}},
		{"critères combinés", shop.ProductFilter{Category: "Informatique", MaxTTC: 3000}, []string{"Souris"}},
		{"catégorie sans tenir compte de la casse", shop.ProductFilter{Category: "informatique"}, []string{"Clavier", "Souris"}},
		{"aucun résultat", shop.ProductFilter{Name: "écran"}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			products, err := s.SearchProducts(tt.filter)
			if err != nil {
				t.Fatalf("SearchProducts : %v", err)
			}
			names := []string{}
			for _, p := range products {
				names = append(names, p.Name)
			}
			if len(names) != len(tt.want) {
				t.Fatalf("résultats %v ; attendu %v", names, tt.want)
			}
			for i := range names {
				if names[i] != tt.want[i] {
					t.Fatalf("résultats %v ; attendu %v", names, tt.want)
				}
			}
		})
	}
}

func TestWithNewRefRetriesOnCollision(t *testing.T) {
	attempts := 0
	ref, err := withNewRef("PDT", func(ref string) error {
		attempts++
		if attempts < 3 {
			return errors.New("UNIQUE constraint failed: products.ref")
		}
		return nil
	})
	if err != nil || attempts != 3 || ref == "" {
		t.Errorf("ref %q, erreur %v après %d essais ; attendu un succès au 3e essai", ref, err, attempts)
	}

	other := errors.New("disque plein")
	if _, err := withNewRef("PDT", func(string) error { return other }); !errors.Is(err, other) {
		t.Errorf("erreur %v ; attendu l'erreur d'origine, sans nouvel essai", err)
	}
}
