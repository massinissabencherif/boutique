package customer

import "testing"

func TestOptionalEuros(t *testing.T) {
	tests := []struct {
		input   string
		want    int64
		wantErr bool
	}{
		{"", 0, false}, // champ laissé vide : critère ignoré
		{"30", 3000, false},
		{"12,5", 1250, false},
		{"abc", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := optionalEuros(tt.input)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("optionalEuros(%q) = %d, %v ; attendu %d (erreur : %v)", tt.input, got, err, tt.want, tt.wantErr)
			}
			if (validateOptionalEuros(tt.input) != nil) != tt.wantErr {
				t.Errorf("validateOptionalEuros(%q) incohérent avec optionalEuros", tt.input)
			}
		})
	}
}
