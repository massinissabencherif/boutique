package tui

import (
	"errors"
	"strconv"

	"boutique/internal/shop"
)

// ValidateQuantity accepte un entier entre 1 et shop.MaxQuantity (saisie d'une quantité).
func ValidateQuantity(s string) error {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 || n > shop.MaxQuantity {
		return errors.New("entrez un nombre entier entre 1 et 999")
	}
	return nil
}
