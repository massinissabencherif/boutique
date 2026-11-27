package store

import (
	"errors"
	"sync"
	"testing"
	"time"

	"boutique/internal/shop"
)

func TestCreateUserDuplicateEmail(t *testing.T) {
	s := newTestStore(t)
	newUser(t, s, "bob@x.fr")
	_, err := s.CreateUser("bob@x.fr", "hash", shop.RoleCustomer, false)
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("erreur %v ; attendu ErrEmailTaken", err)
	}
}

func TestUserByEmail(t *testing.T) {
	s := newTestStore(t)
	created, err := s.CreateUser("bob@x.fr", "le-hash", shop.RoleAdmin, false)
	if err != nil {
		t.Fatal(err)
	}

	u, hash, err := s.UserByEmail("bob@x.fr")
	if err != nil {
		t.Fatalf("UserByEmail : %v", err)
	}
	if hash != "le-hash" || u.ID != created.ID || u.Role != shop.RoleAdmin || u.Confirmed {
		t.Errorf("UserByEmail = %+v, %q ; attendu l'utilisateur créé (admin, non confirmé) et son hash", u, hash)
	}
	if u.CreatedAt.IsZero() {
		t.Error("CreatedAt non renseigné")
	}

	if _, _, err := s.UserByEmail("inconnu@x.fr"); !errors.Is(err, ErrNotFound) {
		t.Errorf("email inconnu : erreur %v ; attendu ErrNotFound", err)
	}
}

func TestUseCode(t *testing.T) {
	tests := []struct {
		name    string
		purpose string
		code    string
		at      time.Time
		want    error
	}{
		{"bon code", PurposeConfirm, "123456", now, nil},
		{"mauvais code", PurposeConfirm, "000000", now, ErrInvalidCode},
		{"code expiré", PurposeConfirm, "123456", now.Add(16 * time.Minute), ErrInvalidCode},
		{"mauvais usage", PurposeReset, "123456", now, ErrInvalidCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			u := newUser(t, s, "bob@x.fr")
			if err := s.SaveCode(u.ID, PurposeConfirm, "123456", now.Add(15*time.Minute)); err != nil {
				t.Fatal(err)
			}
			if err := s.UseCode(u.ID, tt.purpose, tt.code, tt.at); !errors.Is(err, tt.want) {
				t.Errorf("UseCode : erreur %v ; attendu %v", err, tt.want)
			}
		})
	}
}

func TestUseCodeOnlyOnce(t *testing.T) {
	s := newTestStore(t)
	u := newUser(t, s, "bob@x.fr")
	s.SaveCode(u.ID, PurposeConfirm, "111111", now.Add(15*time.Minute))
	s.SaveCode(u.ID, PurposeConfirm, "123456", now.Add(15*time.Minute)) // remplace l'ancien

	if err := s.UseCode(u.ID, PurposeConfirm, "111111", now); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("ancien code : erreur %v ; attendu ErrInvalidCode", err)
	}
	if err := s.UseCode(u.ID, PurposeConfirm, "123456", now); err != nil {
		t.Fatalf("1re utilisation : %v", err)
	}
	if err := s.UseCode(u.ID, PurposeConfirm, "123456", now); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("2e utilisation : erreur %v ; attendu ErrInvalidCode", err)
	}
}

func TestSessions(t *testing.T) {
	s := newTestStore(t)
	u := newUser(t, s, "bob@x.fr")
	if err := s.CreateSession("jeton-a", u.ID, now.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	s.CreateSession("jeton-b", u.ID, now.Add(24*time.Hour))

	got, err := s.SessionUser("jeton-a", now)
	if err != nil || got.Email != "bob@x.fr" {
		t.Fatalf("SessionUser = %+v, %v ; attendu bob@x.fr", got, err)
	}
	if _, err := s.SessionUser("jeton-a", now.Add(25*time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Errorf("session expirée : erreur %v ; attendu ErrNotFound", err)
	}
	if _, err := s.SessionUser("inconnu", now); !errors.Is(err, ErrNotFound) {
		t.Errorf("jeton inconnu : erreur %v ; attendu ErrNotFound", err)
	}

	s.DeleteSession("jeton-a")
	if _, err := s.SessionUser("jeton-a", now); !errors.Is(err, ErrNotFound) {
		t.Errorf("après DeleteSession : erreur %v ; attendu ErrNotFound", err)
	}
	s.DeleteSessions(u.ID)
	if _, err := s.SessionUser("jeton-b", now); !errors.Is(err, ErrNotFound) {
		t.Errorf("après DeleteSessions : erreur %v ; attendu ErrNotFound", err)
	}
}

func TestUpdateConfirmDeleteUser(t *testing.T) {
	s := newTestStore(t)
	other := newUser(t, s, "alice@x.fr")
	u, _ := s.CreateUser("bob@x.fr", "hash", shop.RoleCustomer, false)

	if err := s.UpdateUser(u.ID, "bob2@x.fr", shop.RoleAdmin); err != nil {
		t.Fatalf("UpdateUser : %v", err)
	}
	if err := s.UpdateUser(u.ID, "alice@x.fr", shop.RoleAdmin); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("UpdateUser vers un email pris : erreur %v ; attendu ErrEmailTaken", err)
	}
	if err := s.UpdateUser(999, "x@x.fr", shop.RoleAdmin); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateUser inconnu : erreur %v ; attendu ErrNotFound", err)
	}
	if err := s.ConfirmUser(u.ID); err != nil {
		t.Fatalf("ConfirmUser : %v", err)
	}
	if err := s.SetPassword(u.ID, "nouveau-hash"); err != nil {
		t.Fatalf("SetPassword : %v", err)
	}

	got, err := s.UserByID(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != "bob2@x.fr" || got.Role != shop.RoleAdmin || !got.Confirmed {
		t.Errorf("UserByID = %+v ; attendu bob2@x.fr, admin, confirmé", got)
	}
	if _, hash, _ := s.UserByEmail("bob2@x.fr"); hash != "nouveau-hash" {
		t.Errorf("hash = %q ; attendu nouveau-hash", hash)
	}

	users, err := s.ListUsers()
	if err != nil || len(users) != 2 || users[0].ID != other.ID {
		t.Fatalf("ListUsers = %+v, %v ; attendu 2 utilisateurs triés par id", users, err)
	}

	s.CreateSession("jeton", u.ID, now.Add(time.Hour))
	if err := s.DeleteUser(u.ID); err != nil {
		t.Fatalf("DeleteUser : %v", err)
	}
	if _, err := s.UserByID(u.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("après DeleteUser : erreur %v ; attendu ErrNotFound", err)
	}
	if _, err := s.SessionUser("jeton", now); !errors.Is(err, ErrNotFound) {
		t.Errorf("la session n'a pas été supprimée avec l'utilisateur : %v", err)
	}
	if err := s.DeleteUser(u.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("2e DeleteUser : erreur %v ; attendu ErrNotFound", err)
	}
	if err := s.ConfirmUser(u.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("ConfirmUser inconnu : erreur %v ; attendu ErrNotFound", err)
	}
}

// Point de vigilance n°1 (relecture finale) : un code ne se devine pas par force brute.
func TestUseCodeAttemptsLimited(t *testing.T) {
	s := newTestStore(t)
	u := newUser(t, s, "bob@x.fr")
	s.SaveCode(u.ID, PurposeReset, "123456", now.Add(15*time.Minute))

	for i := 0; i < maxCodeAttempts; i++ {
		if err := s.UseCode(u.ID, PurposeReset, "000000", now); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("essai %d : erreur %v ; attendu ErrInvalidCode", i+1, err)
		}
	}
	if err := s.UseCode(u.ID, PurposeReset, "123456", now); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("bon code après %d échecs : erreur %v ; attendu ErrInvalidCode (code détruit)", maxCodeAttempts, err)
	}
}

// Point de vigilance n°1 (relecture finale) : même envoyé plusieurs fois en même temps, un code ne sert qu'une fois.
func TestUseCodeConcurrent(t *testing.T) {
	s := newTestStore(t)
	u := newUser(t, s, "bob@x.fr")
	s.SaveCode(u.ID, PurposeConfirm, "123456", now.Add(15*time.Minute))

	const n = 8
	results := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = s.UseCode(u.ID, PurposeConfirm, "123456", now)
		}(i)
	}
	wg.Wait()

	accepted := 0
	for _, err := range results {
		if err == nil {
			accepted++
		}
	}
	if accepted != 1 {
		t.Errorf("le code a été accepté %d fois ; attendu 1", accepted)
	}
}
