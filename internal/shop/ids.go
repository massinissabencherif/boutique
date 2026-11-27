package shop

import (
	"crypto/rand"
	"encoding/hex"
)

// Préfixes des identifiants métier.
const (
	PrefixProduct = "PDT"
	PrefixCart    = "BSK"
	PrefixOrder   = "CMD"
)

const refAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// NewRef génère un identifiant métier aléatoire : "PDT-7D2K8N".
// L'unicité est garantie par la base (contrainte UNIQUE), qui fait réessayer en cas de collision.
func NewRef(prefix string) string {
	return prefix + "-" + randomString(refAlphabet, 6)
}

// NewCode génère un code de confirmation à 6 chiffres.
func NewCode() string {
	return randomString("0123456789", 6)
}

// NewToken génère un jeton de session : 32 octets aléatoires en hexadécimal.
func NewToken() string {
	b := make([]byte, 32)
	rand.Read(b) // ne renvoie jamais d'erreur (documentation de crypto/rand)
	return hex.EncodeToString(b)
}

// randomString tire n caractères dans alphabet avec un générateur cryptographique.
func randomString(alphabet string, n int) string {
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}
