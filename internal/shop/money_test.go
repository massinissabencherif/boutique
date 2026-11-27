package shop

import (
	"errors"
	"testing"
)

func TestPriceTTC(t *testing.T) {
	tests := []struct {
		name    string
		ht, ttc int64
	}{
		{"prix rond", 1000, 1200},
		{"arrondi", 999, 1199},
		{"1 centime", 1, 1},
		{"gratuit", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PriceTTC(tt.ht); got != tt.ttc {
				t.Errorf("PriceTTC(%d) = %d ; attendu %d", tt.ht, got, tt.ttc)
			}
		})
	}
}

func TestFormatEuros(t *testing.T) {
	tests := []struct {
		name  string
		cents int64
		want  string
	}{
		{"euros et centimes", 1250, "12,50 €"},
		{"centimes seuls", 5, "0,05 €"},
		{"grand montant", 123456, "1234,56 €"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatEuros(tt.cents); got != tt.want {
				t.Errorf("FormatEuros(%d) = %q ; attendu %q", tt.cents, got, tt.want)
			}
		})
	}
}

func TestParseEuros(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{"virgule", "12,50", 1250, false},
		{"point et une décimale", "12.5", 1250, false},
		{"entier", "12", 1200, false},
		{"espaces", " 0,99 ", 99, false},
		{"texte", "abc", 0, true},
		{"négatif", "-1", 0, true},
		{"trop de décimales", "1,234", 0, true},
		{"vide", "", 0, true},
		{"centimes invalides", "1,a", 0, true},
		{"point et deux décimales", "12.50", 1250, false},
		{"signe dans les centimes", "12.+5", 0, true},
		{"zéro négatif", "-0,50", 0, true},
		{"signe plus", "+5", 0, true},
		{"montant démesuré", "1000001", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEuros(tt.input)
			if tt.wantErr {
				var ve ValidationError
				if !errors.As(err, &ve) || ve.Field != "amount" {
					t.Fatalf("ParseEuros(%q) : erreur %v ; attendu une ValidationError sur amount", tt.input, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseEuros(%q) : erreur inattendue %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseEuros(%q) = %d ; attendu %d", tt.input, got, tt.want)
			}
		})
	}
}
