package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"boutique/internal/shop"
)

// Usages d'un code envoyé par email.
const (
	PurposeConfirm = "confirm"
	PurposeReset   = "reset"
)

// maxCodeAttempts limite les essais sur un code : au-delà, il est détruit (contre la force brute).
const maxCodeAttempts = 5

const userColumns = "id, email, role, confirmed, created_at"

// scanner est satisfaite par *sql.Row et *sql.Rows : on lit un utilisateur de la même façon dans les deux cas.
type scanner interface {
	Scan(dest ...any) error
}

func scanUser(row scanner) (shop.User, error) {
	var u shop.User
	err := row.Scan(&u.ID, &u.Email, &u.Role, &u.Confirmed, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

// CreateUser crée un compte. passwordHash vient de shop.HashPassword.
func (s *Store) CreateUser(email, passwordHash string, role shop.Role, confirmed bool) (shop.User, error) {
	res, err := s.db.Exec("INSERT INTO users (email, password_hash, role, confirmed) VALUES (?, ?, ?, ?)",
		email, passwordHash, role, confirmed)
	if isUnique(err) {
		return shop.User{}, ErrEmailTaken
	}
	if err != nil {
		return shop.User{}, fmt.Errorf("création de l'utilisateur : %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return shop.User{}, err
	}
	return s.UserByID(id)
}

// UserByEmail renvoie l'utilisateur et le hash de son mot de passe.
func (s *Store) UserByEmail(email string) (shop.User, string, error) {
	var u shop.User
	var hash string
	err := s.db.QueryRow("SELECT "+userColumns+", password_hash FROM users WHERE email = ?", email).
		Scan(&u.ID, &u.Email, &u.Role, &u.Confirmed, &u.CreatedAt, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return u, "", ErrNotFound
	}
	return u, hash, err
}

func (s *Store) UserByID(id int64) (shop.User, error) {
	return scanUser(s.db.QueryRow("SELECT "+userColumns+" FROM users WHERE id = ?", id))
}

func (s *Store) ListUsers() ([]shop.User, error) {
	rows, err := s.db.Query("SELECT " + userColumns + " FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []shop.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *Store) UpdateUser(id int64, email string, role shop.Role) error {
	res, err := s.db.Exec("UPDATE users SET email = ?, role = ? WHERE id = ?", email, role, id)
	if isUnique(err) {
		return ErrEmailTaken
	}
	return mustAffect(res, err)
}

func (s *Store) SetPassword(id int64, hash string) error {
	return mustAffect(s.db.Exec("UPDATE users SET password_hash = ? WHERE id = ?", hash, id))
}

func (s *Store) ConfirmUser(id int64) error {
	return mustAffect(s.db.Exec("UPDATE users SET confirmed = 1 WHERE id = ?", id))
}

// DeleteUser supprime le compte. Ses sessions, codes et panier partent avec lui (ON DELETE CASCADE) ;
// ses commandes restent, avec user_id à NULL (ON DELETE SET NULL).
func (s *Store) DeleteUser(id int64) error {
	return mustAffect(s.db.Exec("DELETE FROM users WHERE id = ?", id))
}

// SaveCode enregistre un code, en remplaçant l'éventuel code précédent du même usage.
func (s *Store) SaveCode(userID int64, purpose, code string, expiresAt time.Time) error {
	_, err := s.db.Exec(`INSERT INTO codes (user_id, purpose, code, expires_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id, purpose) DO UPDATE SET code = excluded.code, expires_at = excluded.expires_at, attempts = 0`,
		userID, purpose, code, expiresAt.UTC())
	return err
}

// UseCode vérifie un code puis le supprime : un code ne sert qu'une fois.
// Chaque mauvais essai est compté ; après maxCodeAttempts échecs, le code est détruit,
// ce qui empêche de le deviner en essayant les 1 000 000 combinaisons.
// Tout se passe dans une transaction : deux requêtes simultanées ne peuvent pas utiliser le même code.
func (s *Store) UseCode(userID int64, purpose, code string, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var saved string
	var expiresAt time.Time
	var attempts int
	err = tx.QueryRow("SELECT code, expires_at, attempts FROM codes WHERE user_id = ? AND purpose = ?", userID, purpose).
		Scan(&saved, &expiresAt, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidCode
	}
	if err != nil {
		return err
	}

	where := " WHERE user_id = ? AND purpose = ?"
	switch {
	case saved == code && now.Before(expiresAt):
		_, err = tx.Exec("DELETE FROM codes"+where, userID, purpose) // bon code : utilisé, donc supprimé
	case attempts+1 >= maxCodeAttempts || !now.Before(expiresAt):
		_, err = tx.Exec("DELETE FROM codes"+where, userID, purpose) // trop d'essais ou expiré : détruit
	default:
		_, err = tx.Exec("UPDATE codes SET attempts = attempts + 1"+where, userID, purpose)
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if saved != code || !now.Before(expiresAt) {
		return ErrInvalidCode
	}
	return nil
}

func (s *Store) CreateSession(token string, userID int64, expiresAt time.Time) error {
	_, err := s.db.Exec("INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)", token, userID, expiresAt.UTC())
	return err
}

// SessionUser renvoie l'utilisateur d'une session encore valide, sinon ErrNotFound.
func (s *Store) SessionUser(token string, now time.Time) (shop.User, error) {
	var u shop.User
	var expiresAt time.Time
	err := s.db.QueryRow(`SELECT u.id, u.email, u.role, u.confirmed, u.created_at, s.expires_at
		FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = ?`, token).
		Scan(&u.ID, &u.Email, &u.Role, &u.Confirmed, &u.CreatedAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNotFound
	}
	if err != nil {
		return u, err
	}
	if !now.Before(expiresAt) {
		return u, ErrNotFound
	}
	return u, nil
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}

// DeleteSessions déconnecte un utilisateur partout (après un changement de mot de passe).
func (s *Store) DeleteSessions(userID int64) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	return err
}
