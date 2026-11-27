package shop

import (
	"errors"
	"testing"
)

// checkValidation vérifie qu'err est nil quand field est vide,
// et sinon qu'err est une ValidationError sur le champ field.
func checkValidation(t *testing.T, err error, field string) {
	t.Helper()
	if field == "" {
		if err != nil {
			t.Fatalf("erreur inattendue : %v", err)
		}
		return
	}
	var ve ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("erreur %v ; attendu une ValidationError sur %q", err, field)
	}
	if ve.Field != field {
		t.Fatalf("erreur sur %q ; attendu %q", ve.Field, field)
	}
	if ve.Error() != ve.Message {
		t.Errorf("Error() = %q ; attendu le message %q", ve.Error(), ve.Message)
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Bob@X.fr "); got != "bob@x.fr" {
		t.Errorf("NormalizeEmail = %q ; attendu %q", got, "bob@x.fr")
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
		field string
	}{
		{"valide", "bob@x.fr", ""},
		{"sans arobase", "bob", "email"},
		{"avec un nom", "Bob <bob@x.fr>", "email"},
		{"vide", "", "email"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkValidation(t, ValidateEmail(tt.email), tt.field)
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		field    string
	}{
		{"8 caractères", "12345678", ""},
		{"7 caractères", "1234567", "password"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkValidation(t, ValidatePassword(tt.password), tt.field)
		})
	}
}
