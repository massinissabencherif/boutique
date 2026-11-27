package shop

import (
	"fmt"
	"strconv"
	"strings"
)

// VATPercent est le taux de TVA unique de la boutique.
const VATPercent = 20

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

	e, err := strconv.ParseInt(euros, 10, 64)
	if err != nil || e < 0 {
		return 0, invalid
	}
	if !hasCents {
		return e * 100, nil
	}
	if len(cents) == 0 || len(cents) > 2 {
		return 0, invalid
	}
	if len(cents) == 1 {
		cents += "0" // "12.5" → 50 centimes
	}
	c, err := strconv.ParseInt(cents, 10, 64)
	if err != nil || c < 0 {
		return 0, invalid
	}
	return e*100 + c, nil
}
