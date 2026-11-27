package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"boutique/internal/shop"
	"boutique/internal/store"
)

// readJSON décode le corps de la requête dans v.
func readJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return shop.ValidationError{Field: "body", Message: "requête JSON invalide"}
	}
	return nil
}

// writeJSON envoie v en JSON avec le code HTTP donné.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8") // avant WriteHeader, sinon il est ignoré
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError envoie {"error": msg}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, shop.ErrorResponse{Error: msg})
}

// fail est l'unique endroit où une erreur devient un code HTTP.
func fail(w http.ResponseWriter, err error) {
	var ve shop.ValidationError
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusBadRequest, ve.Message)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrEmailTaken),
		errors.Is(err, store.ErrBadTransition),
		errors.Is(err, store.ErrEmptyCart):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrInvalidCode),
		errors.Is(err, store.ErrReasonRequired),
		errors.Is(err, store.ErrNoItems):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		log.Printf("erreur interne : %v", err) // on loggue ici, en haut de la chaîne
		writeError(w, http.StatusInternalServerError, "erreur interne")
	}
}
