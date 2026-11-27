// Package shop contient les types du domaine (utilisateurs, produits, panier,
// commandes) et les règles métier pures : calcul du TTC, validation des saisies,
// changements de statut, identifiants et mots de passe.
//
// Ce paquet n'accède ni au réseau ni à la base : tout y est testable directement.
// Ses types servent aussi de format JSON entre l'API et les clients.
package shop

import "time"

// Role est le rôle d'un utilisateur.
type Role string

const (
	RoleCustomer Role = "customer"
	RoleAdmin    Role = "admin"
)

// OrderStatus est le statut d'une commande.
type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusPaid      OrderStatus = "paid"
	StatusShipping  OrderStatus = "shipping"
	StatusDelivered OrderStatus = "delivered"
	StatusCancelled OrderStatus = "cancelled"
)

// User est un compte (client ou administrateur). Le hash du mot de passe
// n'en fait pas partie : il ne quitte jamais le paquet store.
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Role      Role      `json:"role"`
	Confirmed bool      `json:"confirmed"`
	CreatedAt time.Time `json:"created_at"`
}

// Product est un article du catalogue. Les prix sont en centimes.
type Product struct {
	Ref         string `json:"ref"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceHT     int64  `json:"price_ht"`
	PriceTTC    int64  `json:"price_ttc"`
}

// ProductFilter regroupe les critères de recherche. Un champ vide ou nul est ignoré.
type ProductFilter struct {
	Name        string
	Description string
	Category    string
	MinHT       int64
	MaxHT       int64
	MinTTC      int64
	MaxTTC      int64
}

// CartItem est une ligne du panier.
type CartItem struct {
	Product  Product `json:"product"`
	Quantity int     `json:"quantity"`
}

// Cart est le panier d'un utilisateur. Ref vide = pas encore de panier.
type Cart struct {
	Ref      string     `json:"ref"`
	Items    []CartItem `json:"items"`
	TotalTTC int64      `json:"total_ttc"`
}

// OrderItem est une ligne de commande : une copie du produit au moment de la commande.
type OrderItem struct {
	ProductRef   string `json:"product_ref"`
	Name         string `json:"name"`
	UnitPriceTTC int64  `json:"unit_price_ttc"`
	Quantity     int    `json:"quantity"`
}

// Order est une commande. UserID vaut 0 si le compte a été supprimé depuis.
type Order struct {
	Ref          string      `json:"ref"`
	UserID       int64       `json:"user_id"`
	UserEmail    string      `json:"user_email"`
	CartRef      string      `json:"cart_ref"`
	Status       OrderStatus `json:"status"`
	CancelReason string      `json:"cancel_reason"`
	CardLast4    string      `json:"card_last4"`
	Items        []OrderItem `json:"items"`
	TotalTTC     int64       `json:"total_ttc"`
	CreatedAt    time.Time   `json:"created_at"`
}

// Card est une carte bancaire saisie au paiement. Elle n'est jamais stockée.
type Card struct {
	Number string `json:"number"`
	Expiry string `json:"expiry"` // MM/AA
	CVC    string `json:"cvc"`
}

// Line est un produit et sa quantité (ajout au panier, création de commande par l'admin).
type Line struct {
	ProductRef string `json:"product_ref"`
	Quantity   int    `json:"quantity"`
}

// Corps des requêtes et réponses de l'API.

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type EmailRequest struct {
	Email string `json:"email"`
}

type CodeRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type ResetRequest struct {
	Email    string `json:"email"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type QuantityRequest struct {
	Quantity int `json:"quantity"`
}

type CreateOrderRequest struct {
	UserID int64  `json:"user_id"`
	Items  []Line `json:"items"`
}

type StatusRequest struct {
	Status OrderStatus `json:"status"`
	Reason string      `json:"reason"`
}

// UserRequest sert à créer ou modifier un utilisateur.
// En modification, un Password vide veut dire « inchangé ».
type UserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     Role   `json:"role"`
}

type ProductRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceHT     int64  `json:"price_ht"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
