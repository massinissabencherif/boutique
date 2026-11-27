package shop

import (
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword : %v", err)
	}
	if !strings.HasPrefix(h, "pbkdf2$600000$") {
		t.Errorf("hash %q : préfixe inattendu", h)
	}
	if !CheckPassword(h, "secret123") {
		t.Error("le bon mot de passe est refusé")
	}
	if CheckPassword(h, "wrong") {
		t.Error("un mauvais mot de passe est accepté")
	}
	h2, _ := HashPassword("secret123")
	if h == h2 {
		t.Error("deux hachages du même mot de passe sont identiques : le sel ne sert pas")
	}
}

func TestCheckPasswordMalformedHash(t *testing.T) {
	tests := []struct {
		name string
		hash string
	}{
		{"vide", ""},
		{"mauvais algorithme", "md5$1$00$00"},
		{"itérations invalides", "pbkdf2$abc$00$00"},
		{"sel invalide", "pbkdf2$1$zz$00"},
		{"hash invalide", "pbkdf2$1$00$zz"},
		{"zéro itération", "pbkdf2$0$00$00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if CheckPassword(tt.hash, "secret123") {
				t.Errorf("CheckPassword(%q) accepté ; attendu refusé", tt.hash)
			}
		})
	}
}
