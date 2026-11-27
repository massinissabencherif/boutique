package shop

import (
	"strconv"
	"strings"
	"time"
)

// ValidateCard vérifie une carte : numéro (13 à 19 chiffres, clé de Luhn),
// date MM/AA non dépassée (la carte est valable jusqu'à la fin du mois) et CVC à 3 chiffres.
func ValidateCard(c Card, now time.Time) error {
	number := strings.ReplaceAll(c.Number, " ", "")
	if len(number) < 13 || len(number) > 19 || !isDigits(number) || !luhn(number) {
		return ValidationError{Field: "card_number", Message: "numéro de carte invalide"}
	}

	badExpiry := ValidationError{Field: "card_expiry", Message: "date d'expiration invalide (MM/AA)"}
	mm, yy, ok := strings.Cut(c.Expiry, "/")
	if !ok || len(mm) != 2 || len(yy) != 2 {
		return badExpiry
	}
	month, err := strconv.Atoi(mm)
	if err != nil || month < 1 || month > 12 {
		return badExpiry
	}
	year, err := strconv.Atoi(yy)
	if err != nil {
		return badExpiry
	}
	// Premier jour du mois qui suit l'expiration : la carte n'est plus valable à partir de là.
	end := time.Date(2000+year, time.Month(month)+1, 1, 0, 0, 0, 0, time.UTC)
	if !now.Before(end) {
		return ValidationError{Field: "card_expiry", Message: "carte expirée"}
	}

	if len(c.CVC) != 3 || !isDigits(c.CVC) {
		return ValidationError{Field: "card_cvc", Message: "CVC invalide"}
	}
	return nil
}

// Last4 renvoie les 4 derniers chiffres du numéro : la seule partie que l'on stocke.
func Last4(number string) string {
	number = strings.ReplaceAll(number, " ", "")
	if len(number) <= 4 {
		return number
	}
	return number[len(number)-4:]
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// luhn applique l'algorithme de Luhn : en partant de la droite, on double un chiffre sur deux
// (en retirant 9 si le résultat dépasse 9) ; la somme doit être un multiple de 10.
func luhn(number string) bool {
	sum := 0
	double := false
	for i := len(number) - 1; i >= 0; i-- {
		d := int(number[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}
