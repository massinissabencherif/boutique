package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"boutique/internal/shop"
	"boutique/internal/store"
)

// userHandler est un handler qui reçoit l'utilisateur connecté.
type userHandler func(w http.ResponseWriter, r *http.Request, u shop.User)

// auth protège une route : sans session valide, la requête s'arrête avec un 401.
func (s *Server) auth(h userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.Store.SessionUser(bearerToken(r), s.Now())
		if err != nil {
			writeError(w, http.StatusUnauthorized, "connexion requise")
			return
		}
		h(w, r, u)
	}
}

// admin protège une route réservée aux administrateurs.
func (s *Server) admin(h userHandler) http.HandlerFunc {
	return s.auth(func(w http.ResponseWriter, r *http.Request, u shop.User) {
		if u.Role != shop.RoleAdmin {
			writeError(w, http.StatusForbidden, "réservé aux administrateurs")
			return
		}
		h(w, r, u)
	})
}

// bearerToken lit le jeton de l'en-tête "Authorization: Bearer <jeton>".
func bearerToken(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token
}

// sendCode génère un code, l'enregistre et l'envoie par email.
func (s *Server) sendCode(u shop.User, purpose string) error {
	code := shop.NewCode()
	if err := s.Store.SaveCode(u.ID, purpose, code, s.Now().Add(codeTTL)); err != nil {
		return err
	}
	action := "confirmer votre inscription"
	if purpose == store.PurposeReset {
		action = "choisir un nouveau mot de passe"
	}
	body := fmt.Sprintf("Votre code pour %s : %s\nIl est valable 15 minutes.", action, code)
	return s.Mail.Send(u.Email, "Votre code Boutique", body)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req shop.Credentials
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	email := shop.NormalizeEmail(req.Email)
	if err := shop.ValidateEmail(email); err != nil {
		fail(w, err)
		return
	}
	if err := shop.ValidatePassword(req.Password); err != nil {
		fail(w, err)
		return
	}
	hash, err := shop.HashPassword(req.Password)
	if err != nil {
		fail(w, err)
		return
	}
	u, err := s.Store.CreateUser(email, hash, shop.RoleCustomer, false)
	if err != nil {
		fail(w, err)
		return
	}
	if err := s.sendCode(u, store.PurposeConfirm); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) confirm(w http.ResponseWriter, r *http.Request) {
	var req shop.CodeRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	u, _, err := s.Store.UserByEmail(shop.NormalizeEmail(req.Email))
	if errors.Is(err, store.ErrNotFound) {
		err = store.ErrInvalidCode // on ne révèle pas si le compte existe
	}
	if err == nil {
		err = s.Store.UseCode(u.ID, store.PurposeConfirm, req.Code, s.Now())
	}
	if err == nil {
		err = s.Store.ConfirmUser(u.ID)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// resendConfirmation renvoie un code aux comptes non confirmés. Sinon, il ne fait rien,
// mais répond pareil : la réponse ne dit pas si le compte existe.
func (s *Server) resendConfirmation(w http.ResponseWriter, r *http.Request) {
	var req shop.EmailRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	u, _, err := s.Store.UserByEmail(shop.NormalizeEmail(req.Email))
	if err == nil && !u.Confirmed {
		err = s.sendCode(u, store.PurposeConfirm)
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req shop.Credentials
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	u, hash, err := s.Store.UserByEmail(shop.NormalizeEmail(req.Email))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		fail(w, err)
		return
	}
	// Même message que l'email soit inconnu ou le mot de passe faux.
	if err != nil || !shop.CheckPassword(hash, req.Password) {
		writeError(w, http.StatusUnauthorized, "email ou mot de passe incorrect")
		return
	}
	if !u.Confirmed {
		writeError(w, http.StatusForbidden, "compte non confirmé")
		return
	}
	token := shop.NewToken()
	if err := s.Store.CreateSession(token, u.ID, s.Now().Add(sessionTTL)); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, shop.LoginResponse{Token: token, User: u})
}

// forgotPassword envoie un code de réinitialisation. Il répond 204 dans tous les cas.
func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var req shop.EmailRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	u, _, err := s.Store.UserByEmail(shop.NormalizeEmail(req.Email))
	if err == nil {
		err = s.sendCode(u, store.PurposeReset)
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// resetPassword change le mot de passe avec le code reçu, puis ferme toutes les sessions.
func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	var req shop.ResetRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, err)
		return
	}
	if err := shop.ValidatePassword(req.Password); err != nil {
		fail(w, err)
		return
	}
	u, _, err := s.Store.UserByEmail(shop.NormalizeEmail(req.Email))
	if errors.Is(err, store.ErrNotFound) {
		err = store.ErrInvalidCode
	}
	if err == nil {
		err = s.Store.UseCode(u.ID, store.PurposeReset, req.Code, s.Now())
	}
	if err != nil {
		fail(w, err)
		return
	}
	hash, err := shop.HashPassword(req.Password)
	if err == nil {
		err = s.Store.SetPassword(u.ID, hash)
	}
	if err == nil {
		err = s.Store.DeleteSessions(u.ID)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, u shop.User) {
	if err := s.Store.DeleteSession(bearerToken(r)); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, u shop.User) {
	writeJSON(w, http.StatusOK, u)
}
