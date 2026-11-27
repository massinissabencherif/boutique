package store

import (
	"database/sql"
	"errors"

	"boutique/internal/shop"
)

// Cart renvoie le panier de l'utilisateur ; un panier vide (Ref "") s'il n'en a pas.
func (s *Store) Cart(userID int64) (shop.Cart, error) {
	cart, _, err := loadCart(s.db, userID)
	return cart, err
}

// loadCart lit le panier et son id interne (0 s'il n'existe pas).
func loadCart(q querier, userID int64) (shop.Cart, int64, error) {
	cart := shop.Cart{Items: []shop.CartItem{}}
	var cartID int64
	err := q.QueryRow("SELECT id, ref FROM carts WHERE user_id = ?", userID).Scan(&cartID, &cart.Ref)
	if errors.Is(err, sql.ErrNoRows) {
		return cart, 0, nil
	}
	if err != nil {
		return cart, 0, err
	}

	rows, err := q.Query(`SELECT p.ref, p.name, p.description, p.category, p.price_ht, p.price_ttc, ci.quantity
		FROM cart_items ci JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = ? ORDER BY p.name`, cartID)
	if err != nil {
		return cart, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var item shop.CartItem
		p := &item.Product
		if err := rows.Scan(&p.Ref, &p.Name, &p.Description, &p.Category, &p.PriceHT, &p.PriceTTC, &item.Quantity); err != nil {
			return cart, 0, err
		}
		cart.Items = append(cart.Items, item)
		cart.TotalTTC += p.PriceTTC * int64(item.Quantity)
	}
	return cart, cartID, rows.Err()
}

// AddToCart ajoute qty exemplaires d'un produit ; la quantité s'additionne si le produit y est déjà.
// Le panier est créé au premier ajout.
func (s *Store) AddToCart(userID int64, productRef string, qty int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // sans effet si Commit a réussi

	productID, err := productID(tx, productRef)
	if err != nil {
		return err
	}

	_, cartID, err := loadCart(tx, userID)
	if err != nil {
		return err
	}
	if cartID == 0 {
		_, err = withNewRef(shop.PrefixCart, func(ref string) error {
			res, err := tx.Exec("INSERT INTO carts (ref, user_id) VALUES (?, ?)", ref, userID)
			if err != nil {
				return err
			}
			cartID, err = res.LastInsertId()
			return err
		})
		if err != nil {
			return err
		}
	}

	_, err = tx.Exec(`INSERT INTO cart_items (cart_id, product_id, quantity) VALUES (?, ?, ?)
		ON CONFLICT (cart_id, product_id) DO UPDATE SET quantity = quantity + excluded.quantity`,
		cartID, productID, qty)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// SetCartQuantity fixe la quantité d'un produit déjà dans le panier ; 0 le retire.
func (s *Store) SetCartQuantity(userID int64, productRef string, qty int) error {
	productID, err := productID(s.db, productRef)
	if err != nil {
		return err
	}
	where := " WHERE product_id = ? AND cart_id = (SELECT id FROM carts WHERE user_id = ?)"
	if qty == 0 {
		return mustAffect(s.db.Exec("DELETE FROM cart_items"+where, productID, userID))
	}
	return mustAffect(s.db.Exec("UPDATE cart_items SET quantity = ?"+where, qty, productID, userID))
}

// productID traduit une référence métier en id interne.
func productID(q querier, ref string) (int64, error) {
	var id int64
	err := q.QueryRow("SELECT id FROM products WHERE ref = ?", ref).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}
