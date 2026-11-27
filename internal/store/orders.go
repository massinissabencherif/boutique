package store

import (
	"database/sql"
	"errors"
	"strings"

	"boutique/internal/shop"
)

// Checkout paie le panier de l'utilisateur : en une seule transaction, il crée une commande « payé »
// qui copie les articles du panier, puis supprime le panier.
// Si quoi que ce soit échoue, rien n'est écrit.
func (s *Store) Checkout(userID int64, cardLast4 string) (shop.Order, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return shop.Order{}, err
	}
	defer tx.Rollback()

	cart, cartID, err := loadCart(tx, userID)
	if err != nil {
		return shop.Order{}, err
	}
	if cartID == 0 || len(cart.Items) == 0 {
		return shop.Order{}, ErrEmptyCart
	}
	email, err := userEmail(tx, userID)
	if err != nil {
		return shop.Order{}, err
	}

	items := []shop.OrderItem{}
	for _, it := range cart.Items {
		items = append(items, shop.OrderItem{
			ProductRef:   it.Product.Ref,
			Name:         it.Product.Name,
			UnitPriceTTC: it.Product.PriceTTC,
			Quantity:     it.Quantity,
		})
	}
	ref, err := insertOrder(tx, userID, email, cart.Ref, shop.StatusPaid, cardLast4, items)
	if err != nil {
		return shop.Order{}, err
	}
	if _, err := tx.Exec("DELETE FROM carts WHERE id = ?", cartID); err != nil {
		return shop.Order{}, err
	}
	if err := tx.Commit(); err != nil {
		return shop.Order{}, err
	}
	return orderByRef(s.db, ref)
}

// CreateOrder crée, pour le compte d'un client, une commande « en attente » que le client paiera.
// Une même référence présente plusieurs fois voit ses quantités additionnées.
func (s *Store) CreateOrder(userID int64, lines []shop.Line) (shop.Order, error) {
	if len(lines) == 0 {
		return shop.Order{}, ErrNoItems
	}
	tx, err := s.db.Begin()
	if err != nil {
		return shop.Order{}, err
	}
	defer tx.Rollback()

	email, err := userEmail(tx, userID)
	if err != nil {
		return shop.Order{}, err
	}

	// Regroupe les lignes par produit, en gardant l'ordre de saisie.
	quantities := make(map[string]int)
	refs := []string{}
	for _, l := range lines {
		if _, seen := quantities[l.ProductRef]; !seen {
			refs = append(refs, l.ProductRef)
		}
		quantities[l.ProductRef] += l.Quantity
	}

	items := []shop.OrderItem{}
	for _, ref := range refs {
		p, err := scanProduct(tx.QueryRow("SELECT "+productColumns+" FROM products WHERE ref = ?", ref))
		if err != nil {
			return shop.Order{}, err
		}
		items = append(items, shop.OrderItem{ProductRef: p.Ref, Name: p.Name, UnitPriceTTC: p.PriceTTC, Quantity: quantities[ref]})
	}

	ref, err := insertOrder(tx, userID, email, "", shop.StatusPending, "", items)
	if err != nil {
		return shop.Order{}, err
	}
	if err := tx.Commit(); err != nil {
		return shop.Order{}, err
	}
	return orderByRef(s.db, ref)
}

// PayOrder paie une commande « en attente » appartenant à l'utilisateur.
// La commande d'un autre client répond ErrNotFound : on ne révèle pas qu'elle existe.
func (s *Store) PayOrder(userID int64, ref, cardLast4 string) (shop.Order, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return shop.Order{}, err
	}
	defer tx.Rollback()

	var status shop.OrderStatus
	err = tx.QueryRow("SELECT status FROM orders WHERE ref = ? AND user_id = ?", ref, userID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return shop.Order{}, ErrNotFound
	}
	if err != nil {
		return shop.Order{}, err
	}
	if !shop.CanTransition(status, shop.StatusPaid) {
		return shop.Order{}, ErrBadTransition
	}
	if _, err := tx.Exec("UPDATE orders SET status = ?, card_last4 = ? WHERE ref = ?", shop.StatusPaid, cardLast4, ref); err != nil {
		return shop.Order{}, err
	}
	if err := tx.Commit(); err != nil {
		return shop.Order{}, err
	}
	return orderByRef(s.db, ref)
}

// SetOrderStatus change le statut d'une commande (administration), en respectant shop.CanTransition.
// Une annulation exige une raison.
func (s *Store) SetOrderStatus(ref string, to shop.OrderStatus, reason string) (shop.Order, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return shop.Order{}, err
	}
	defer tx.Rollback()

	var from shop.OrderStatus
	err = tx.QueryRow("SELECT status FROM orders WHERE ref = ?", ref).Scan(&from)
	if errors.Is(err, sql.ErrNoRows) {
		return shop.Order{}, ErrNotFound
	}
	if err != nil {
		return shop.Order{}, err
	}
	if !shop.CanTransition(from, to) {
		return shop.Order{}, ErrBadTransition
	}
	reason = strings.TrimSpace(reason)
	if to != shop.StatusCancelled {
		reason = ""
	} else if reason == "" {
		return shop.Order{}, ErrReasonRequired
	}
	if _, err := tx.Exec("UPDATE orders SET status = ?, cancel_reason = ? WHERE ref = ?", to, reason, ref); err != nil {
		return shop.Order{}, err
	}
	if err := tx.Commit(); err != nil {
		return shop.Order{}, err
	}
	return orderByRef(s.db, ref)
}

// UserOrders renvoie les commandes d'un client, les plus récentes d'abord.
func (s *Store) UserOrders(userID int64) ([]shop.Order, error) {
	return listOrders(s.db, "WHERE user_id = ?", userID)
}

// Orders renvoie toutes les commandes, ou celles d'un statut donné ("" = toutes).
func (s *Store) Orders(status shop.OrderStatus) ([]shop.Order, error) {
	if status == "" {
		return listOrders(s.db, "")
	}
	return listOrders(s.db, "WHERE status = ?", status)
}

func orderByRef(q querier, ref string) (shop.Order, error) {
	orders, err := listOrders(q, "WHERE ref = ?", ref)
	if err != nil {
		return shop.Order{}, err
	}
	if len(orders) == 0 {
		return shop.Order{}, ErrNotFound
	}
	return orders[0], nil
}

// listOrders lit les commandes qui respectent where, puis les articles de chacune.
func listOrders(q querier, where string, args ...any) ([]shop.Order, error) {
	rows, err := q.Query(`SELECT id, ref, user_id, user_email, cart_ref, status, cancel_reason, card_last4, created_at
		FROM orders `+where+` ORDER BY id DESC`, args...)
	if err != nil {
		return nil, err
	}
	orders := []shop.Order{}
	ids := []int64{}
	for rows.Next() {
		var o shop.Order
		var id int64
		var userID sql.NullInt64 // NULL si le compte a été supprimé
		err := rows.Scan(&id, &o.Ref, &userID, &o.UserEmail, &o.CartRef, &o.Status, &o.CancelReason, &o.CardLast4, &o.CreatedAt)
		if err != nil {
			rows.Close()
			return nil, err
		}
		o.UserID = userID.Int64
		orders = append(orders, o)
		ids = append(ids, id)
	}
	// On referme avant de lire les articles : avec une seule connexion, deux lectures ne peuvent pas être ouvertes en même temps.
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range orders {
		items, err := orderItems(q, ids[i])
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
		for _, it := range items {
			orders[i].TotalTTC += it.UnitPriceTTC * int64(it.Quantity)
		}
	}
	return orders, nil
}

func orderItems(q querier, orderID int64) ([]shop.OrderItem, error) {
	rows, err := q.Query("SELECT product_ref, name, unit_price_ttc, quantity FROM order_items WHERE order_id = ? ORDER BY name", orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []shop.OrderItem{}
	for rows.Next() {
		var it shop.OrderItem
		if err := rows.Scan(&it.ProductRef, &it.Name, &it.UnitPriceTTC, &it.Quantity); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// insertOrder écrit une commande et ses articles, et renvoie sa référence.
func insertOrder(q querier, userID int64, email, cartRef string, status shop.OrderStatus, cardLast4 string, items []shop.OrderItem) (string, error) {
	var orderID int64
	ref, err := withNewRef(shop.PrefixOrder, func(ref string) error {
		res, err := q.Exec(`INSERT INTO orders (ref, user_id, user_email, cart_ref, status, card_last4)
			VALUES (?, ?, ?, ?, ?, ?)`, ref, userID, email, cartRef, status, cardLast4)
		if err != nil {
			return err
		}
		orderID, err = res.LastInsertId()
		return err
	})
	if err != nil {
		return "", err
	}
	for _, it := range items {
		_, err := q.Exec("INSERT INTO order_items (order_id, product_ref, name, unit_price_ttc, quantity) VALUES (?, ?, ?, ?, ?)",
			orderID, it.ProductRef, it.Name, it.UnitPriceTTC, it.Quantity)
		if err != nil {
			return "", err
		}
	}
	return ref, nil
}

func userEmail(q querier, userID int64) (string, error) {
	var email string
	err := q.QueryRow("SELECT email FROM users WHERE id = ?", userID).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return email, err
}
