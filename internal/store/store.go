// Package store regroupe tout l'accès à la base SQLite, via database/sql.
//
// Chaque opération est une méthode de Store. Quand plusieurs écritures doivent
// réussir ensemble (payer un panier, par exemple), elles passent dans une transaction.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite" // driver SQLite écrit en Go pur, enregistré sous le nom "sqlite"
)

// Erreurs renvoyées par le store. Les messages sont affichés tels quels à l'utilisateur.
var (
	ErrNotFound       = errors.New("introuvable")
	ErrEmailTaken     = errors.New("cet email est déjà utilisé")
	ErrInvalidCode    = errors.New("code invalide ou expiré")
	ErrEmptyCart      = errors.New("le panier est vide")
	ErrNoItems        = errors.New("la commande doit contenir au moins un produit")
	ErrBadTransition  = errors.New("changement de statut impossible")
	ErrReasonRequired = errors.New("une raison est obligatoire pour annuler")
)

// Store donne accès à la base.
type Store struct {
	db *sql.DB
}

// Open ouvre (ou crée) la base au chemin donné et applique le schéma.
func Open(path string) (*Store, error) {
	// foreign_keys : SQLite n'applique les clés étrangères (et donc les ON DELETE) que si on le demande.
	// busy_timeout : attendre jusqu'à 5 s si la base est occupée plutôt qu'échouer tout de suite.
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("ouverture de la base : %w", err)
	}
	// SQLite n'accepte qu'un écrivain à la fois : une seule connexion évite les conflits.
	// Conséquence : dans une transaction, il faut passer par tx et jamais par s.db.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("création du schéma : %w", err)
	}
	return &Store{db: db}, nil
}

// Close ferme la base.
func (s *Store) Close() error {
	return s.db.Close()
}

// querier est satisfaite à la fois par *sql.DB et par *sql.Tx.
// Une fonction qui reçoit un querier marche donc dans une transaction comme en dehors.
type querier interface {
	QueryRow(query string, args ...any) *sql.Row
	Query(query string, args ...any) (*sql.Rows, error)
	Exec(query string, args ...any) (sql.Result, error)
}

// isUnique dit si err vient d'une contrainte UNIQUE violée (email ou référence déjà prise).
func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// mustAffect renvoie ErrNotFound si la requête n'a modifié aucune ligne.
func mustAffect(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
