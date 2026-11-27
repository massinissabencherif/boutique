package tui

import (
	"errors"
	"strconv"
)

// ValidateQuantity accepte un entier strictement positif (saisie d'une quantité).
func ValidateQuantity(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return errors.New("entrez un nombre entier supérieur à 0")
	}
	return nil
}
