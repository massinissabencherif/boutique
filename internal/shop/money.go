package shop

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	// VATPercent est le taux de TVA unique de la boutique.
	VATPercent = 20
	// MaxPrice est le prix HT maximal d'un produit (1 000 000 €, en centimes) : au-delà, les calculs déborderaient.
	MaxPrice = 100000000
	// MaxQuantity est la quantité maximale d'un produit dans une même saisie.
	MaxQuantity = 999
)

// PriceTTC calcule le prix TTC (en centimes) à partir du prix HT, arrondi au centime le plus proche.
func PriceTTC(ht int64) int64 {
	return (ht*(100+VATPercent) + 50) / 100
}

// FormatEuros affiche un montant en centimes : 1250 → "12,50 €".
func FormatEuros(cents int64) string {
	return fmt.Sprintf("%d,%02d €", cents/100, cents%100)
}

// ParseEuros convertit une saisie en euros ("12,50", "12.5", "12") en centimes.
func ParseEuros(s string) (int64, error) {
	invalid := ValidationError{Field: "amount", Message: "montant invalide"}

	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	euros, cents, hasCents := strings.Cut(s, ".")
	// Uniquement des chiffres : pas de signe ("-0,50", "+5"), pas d'espace au milieu.
	if euros == "" || !isDigits(euros) || !isDigits(cents) || len(cents) > 2 || (hasCents && cents == "") {
		return 0, invalid
	}
	if len(cents) == 1 {
		cents += "0" // "12.5" → 50 centimes
	}

	e, err := strconv.ParseInt(euros, 10, 64)
	if err != nil || e > MaxPrice/100 {
		return 0, invalid
	}
	c := int64(0)
	if cents != "" {
		c, _ = strconv.ParseInt(cents, 10, 64) // 2 chiffres au plus, vérifiés ci-dessus
	}
	return e*100 + c, nil
}
