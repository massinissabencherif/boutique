package shop

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
)

const (
	pbkdf2Iterations = 600000 // recommandation OWASP pour PBKDF2-SHA256
	minPasswordLen   = 8
)

// NormalizeEmail nettoie un email pour qu'une même adresse soit toujours écrite pareil.
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ValidateEmail refuse tout ce qui n'est pas une adresse nue ("bob@x.fr").
func ValidateEmail(s string) error {
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return ValidationError{Field: "email", Message: "email invalide"}
	}
	return nil
}

// ValidatePassword impose une longueur minimale.
func ValidatePassword(s string) error {
	if len(s) < minPasswordLen {
		return ValidationError{Field: "password", Message: "le mot de passe doit faire au moins 8 caractères"}
	}
	return nil
}

// HashPassword renvoie "pbkdf2$<itérations>$<sel hex>$<hash hex>".
// Le sel aléatoire fait que deux mots de passe identiques ont des hash différents.
func HashPassword(pw string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, pw, salt, pbkdf2Iterations, 32)
	if err != nil {
		return "", fmt.Errorf("hachage du mot de passe : %w", err)
	}
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdf2Iterations, hex.EncodeToString(salt), hex.EncodeToString(key)), nil
}

// CheckPassword recalcule le hash avec le même sel et compare en temps constant.
func CheckPassword(hash, pw string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pw, salt, iterations, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}
