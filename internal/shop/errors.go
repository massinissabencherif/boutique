package shop

// ValidationError signale une saisie invalide. Field nomme le champ fautif,
// Message est déjà rédigé pour l'utilisateur (en français).
//
// L'API la reconnaît avec errors.As et répond 400.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}
