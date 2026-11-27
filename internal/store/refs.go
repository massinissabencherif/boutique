package store

import (
	"fmt"

	"boutique/internal/shop"
)

const refAttempts = 5

// withNewRef tire une référence métier et appelle insert avec elle.
// Si l'insertion échoue parce que la référence existe déjà (contrainte UNIQUE),
// on en tire une autre, jusqu'à 5 fois.
func withNewRef(prefix string, insert func(ref string) error) (string, error) {
	for i := 0; i < refAttempts; i++ {
		ref := shop.NewRef(prefix)
		err := insert(ref)
		if err == nil {
			return ref, nil
		}
		if !isUnique(err) {
			return "", err
		}
	}
	return "", fmt.Errorf("aucune référence %s libre après %d essais", prefix, refAttempts)
}
