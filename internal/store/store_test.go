package store

import (
	"path/filepath"
	"testing"
	"time"

	"boutique/internal/shop"
)

// now est l'heure de référence des tests : elle ne dépend pas de l'horloge.
var now = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

// newTestStore ouvre une base neuve dans un dossier temporaire, supprimé à la fin du test.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// newUser crée un client confirmé.
func newUser(t *testing.T, s *Store, email string) shop.User {
	t.Helper()
	u, err := s.CreateUser(email, "hash", shop.RoleCustomer, true)
	if err != nil {
		t.Fatalf("CreateUser(%s) : %v", email, err)
	}
	return u
}

func TestOpenTwiceKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	newUser(t, s, "bob@x.fr")
	s.Close()

	s, err = Open(path) // le schéma est réappliqué sans effacer les données
	if err != nil {
		t.Fatalf("2e Open : %v", err)
	}
	defer s.Close()
	if _, _, err := s.UserByEmail("bob@x.fr"); err != nil {
		t.Errorf("utilisateur perdu après réouverture : %v", err)
	}
}
