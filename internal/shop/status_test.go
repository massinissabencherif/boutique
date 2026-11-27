package shop

import "testing"

func TestCanTransition(t *testing.T) {
	tests := []struct {
		from, to OrderStatus
		want     bool
	}{
		{StatusPending, StatusPaid, true},
		{StatusPending, StatusCancelled, true},
		{StatusPaid, StatusShipping, true},
		{StatusPaid, StatusCancelled, true},
		{StatusShipping, StatusDelivered, true},
		{StatusPending, StatusShipping, false},
		{StatusShipping, StatusCancelled, false},
		{StatusDelivered, StatusCancelled, false},
		{StatusCancelled, StatusPaid, false},
		{StatusPaid, StatusPaid, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.from)+"→"+string(tt.to), func(t *testing.T) {
			if got := CanTransition(tt.from, tt.to); got != tt.want {
				t.Errorf("CanTransition(%s, %s) = %v ; attendu %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestStatusLabelAndValid(t *testing.T) {
	tests := []struct {
		status OrderStatus
		label  string
		valid  bool
	}{
		{StatusPending, "en attente", true},
		{StatusPaid, "payé", true},
		{StatusShipping, "en cours de livraison", true},
		{StatusDelivered, "livré", true},
		{StatusCancelled, "annulé", true},
		{"foo", "foo", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if got := tt.status.Label(); got != tt.label {
				t.Errorf("Label() = %q ; attendu %q", got, tt.label)
			}
			if got := tt.status.Valid(); got != tt.valid {
				t.Errorf("Valid() = %v ; attendu %v", got, tt.valid)
			}
		})
	}
}

func TestNextStatuses(t *testing.T) {
	tests := []struct {
		from OrderStatus
		want []OrderStatus
	}{
		{StatusPending, []OrderStatus{StatusPaid, StatusCancelled}},
		{StatusShipping, []OrderStatus{StatusDelivered}},
		{StatusDelivered, nil},
	}
	for _, tt := range tests {
		t.Run(string(tt.from), func(t *testing.T) {
			got := NextStatuses(tt.from)
			if len(got) != len(tt.want) {
				t.Fatalf("NextStatuses(%s) = %v ; attendu %v", tt.from, got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("NextStatuses(%s) = %v ; attendu %v", tt.from, got, tt.want)
				}
			}
		})
	}
	if len(Statuses) != 5 || Statuses[0] != StatusPending {
		t.Errorf("Statuses = %v ; attendu les 5 statuts dans l'ordre de vie d'une commande", Statuses)
	}
}
