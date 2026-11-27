package store

import (
	"database/sql"
	"errors"
	"fmt"

	"boutique/internal/shop"
)

const productColumns = "ref, name, description, category, price_ht, price_ttc"

func scanProduct(row scanner) (shop.Product, error) {
	var p shop.Product
	err := row.Scan(&p.Ref, &p.Name, &p.Description, &p.Category, &p.PriceHT, &p.PriceTTC)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

// CreateProduct ajoute un produit au catalogue. Le prix TTC est calculé une fois pour toutes ici.
func (s *Store) CreateProduct(req shop.ProductRequest) (shop.Product, error) {
	p := shop.Product{
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		PriceHT:     req.PriceHT,
		PriceTTC:    shop.PriceTTC(req.PriceHT),
	}
	ref, err := withNewRef(shop.PrefixProduct, func(ref string) error {
		_, err := s.db.Exec("INSERT INTO products ("+productColumns+") VALUES (?, ?, ?, ?, ?, ?)",
			ref, p.Name, p.Description, p.Category, p.PriceHT, p.PriceTTC)
		return err
	})
	if err != nil {
		return shop.Product{}, fmt.Errorf("création du produit : %w", err)
	}
	p.Ref = ref
	return p, nil
}

func (s *Store) ProductByRef(ref string) (shop.Product, error) {
	return scanProduct(s.db.QueryRow("SELECT "+productColumns+" FROM products WHERE ref = ?", ref))
}

// SearchProducts renvoie les produits qui respectent tous les filtres renseignés, triés par nom.
// La requête est construite morceau par morceau : une condition par filtre non vide.
func (s *Store) SearchProducts(f shop.ProductFilter) ([]shop.Product, error) {
	query := "SELECT " + productColumns + " FROM products WHERE 1=1"
	args := []any{}

	if f.Name != "" {
		query += " AND name LIKE ?" // LIKE ignore la casse (pour les lettres sans accent)
		args = append(args, "%"+f.Name+"%")
	}
	if f.Description != "" {
		query += " AND description LIKE ?"
		args = append(args, "%"+f.Description+"%")
	}
	if f.Category != "" {
		query += " AND category = ? COLLATE NOCASE" // « informatique » trouve « Informatique »
		args = append(args, f.Category)
	}
	if f.MinHT > 0 {
		query += " AND price_ht >= ?"
		args = append(args, f.MinHT)
	}
	if f.MaxHT > 0 {
		query += " AND price_ht <= ?"
		args = append(args, f.MaxHT)
	}
	if f.MinTTC > 0 {
		query += " AND price_ttc >= ?"
		args = append(args, f.MinTTC)
	}
	if f.MaxTTC > 0 {
		query += " AND price_ttc <= ?"
		args = append(args, f.MaxTTC)
	}
	query += " ORDER BY name"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []shop.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}
