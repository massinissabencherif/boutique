package shop

// transitions liste, pour chaque statut, les statuts vers lesquels une commande peut passer.
// C'est l'unique table de règles : l'API comme les interfaces s'appuient dessus.
var transitions = map[OrderStatus][]OrderStatus{
	StatusPending:  {StatusPaid, StatusCancelled},
	StatusPaid:     {StatusShipping, StatusCancelled},
	StatusShipping: {StatusDelivered},
}

// Statuses liste tous les statuts, dans l'ordre de vie d'une commande.
var Statuses = []OrderStatus{StatusPending, StatusPaid, StatusShipping, StatusDelivered, StatusCancelled}

// NextStatuses renvoie les statuts vers lesquels une commande peut passer depuis from.
func NextStatuses(from OrderStatus) []OrderStatus {
	return transitions[from]
}

// CanTransition dit si une commande peut passer du statut from au statut to.
func CanTransition(from, to OrderStatus) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

var labels = map[OrderStatus]string{
	StatusPending:   "en attente",
	StatusPaid:      "payé",
	StatusShipping:  "en cours de livraison",
	StatusDelivered: "livré",
	StatusCancelled: "annulé",
}

// Label renvoie le libellé français du statut.
func (s OrderStatus) Label() string {
	if label, ok := labels[s]; ok {
		return label
	}
	return string(s)
}

// Valid dit si le statut existe.
func (s OrderStatus) Valid() bool {
	_, ok := labels[s]
	return ok
}
