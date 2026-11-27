package shop

import (
	"testing"
	"time"
)

func TestValidateCard(t *testing.T) {
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	valid := Card{Number: "4242 4242 4242 4242", Expiry: "11/26", CVC: "123"}

	tests := []struct {
		name  string
		edit  func(c *Card)
		field string
	}{
		{"carte valide jusqu'à la fin du mois", func(c *Card) {}, ""},
		{"Mastercard de test (chiffres doublés > 9)", func(c *Card) { c.Number = "5555 5555 5555 4444" }, ""},
		{"Luhn faux", func(c *Card) { c.Number = "4242424242424241" }, "card_number"},
		{"trop court", func(c *Card) { c.Number = "4242" }, "card_number"},
		{"lettres", func(c *Card) { c.Number = "4242 4242 4242 424a" }, "card_number"},
		{"expirée", func(c *Card) { c.Expiry = "10/26" }, "card_expiry"},
		{"mois 13", func(c *Card) { c.Expiry = "13/27" }, "card_expiry"},
		{"mois sur un chiffre", func(c *Card) { c.Expiry = "1/27" }, "card_expiry"},
		{"sans barre", func(c *Card) { c.Expiry = "1127" }, "card_expiry"},
		{"année non numérique", func(c *Card) { c.Expiry = "11/ab" }, "card_expiry"},
		{"CVC court", func(c *Card) { c.CVC = "12" }, "card_cvc"},
		{"CVC avec lettre", func(c *Card) { c.CVC = "12a" }, "card_cvc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card := valid
			tt.edit(&card)
			checkValidation(t, ValidateCard(card, now), tt.field)
		})
	}
}

func TestLast4(t *testing.T) {
	if got := Last4("4242 4242 4242 1234"); got != "1234" {
		t.Errorf("Last4 = %q ; attendu %q", got, "1234")
	}
	if got := Last4("12"); got != "12" {
		t.Errorf("Last4 d'un numéro court = %q ; attendu %q", got, "12")
	}
}
