package shop

import (
	"regexp"
	"testing"
)

func TestNewRef(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
	}{
		{"produit", PrefixProduct},
		{"panier", PrefixCart},
		{"commande", PrefixOrder},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pattern := regexp.MustCompile("^" + tt.prefix + "-[0-9A-Z]{6}$")
			if ref := NewRef(tt.prefix); !pattern.MatchString(ref) {
				t.Errorf("NewRef(%q) = %q ; format inattendu", tt.prefix, ref)
			}
		})
	}
}

func TestNewRefIsRandom(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		seen[NewRef(PrefixOrder)] = true
	}
	if len(seen) < 99 {
		t.Errorf("100 appels à NewRef → %d références distinctes ; attendu au moins 99", len(seen))
	}
}

func TestNewCode(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9]{6}$`)
	for i := 0; i < 20; i++ {
		if code := NewCode(); !pattern.MatchString(code) {
			t.Fatalf("NewCode() = %q ; attendu 6 chiffres", code)
		}
	}
}

func TestNewToken(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{64}$`)
	a, b := NewToken(), NewToken()
	if !pattern.MatchString(a) {
		t.Errorf("NewToken() = %q ; attendu 64 caractères hexadécimaux", a)
	}
	if a == b {
		t.Error("deux jetons identiques")
	}
}
