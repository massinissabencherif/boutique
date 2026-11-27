// Package client appelle l'API de la boutique en HTTP.
//
// Les deux interfaces (client et administration) l'utilisent : elles ne touchent
// jamais à la base directement, tout passe par l'API.
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"boutique/internal/shop"
)

// APIError est une erreur renvoyée par l'API ; Message est déjà en français.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return e.Message
}

// Client garde l'adresse de l'API et le jeton de la session en cours.
type Client struct {
	BaseURL string
	Token   string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{BaseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

// do envoie in en JSON (s'il n'est pas nil) et décode la réponse dans out (s'il n'est pas nil).
func (c *Client) do(method, path string, in, out any) error {
	var body bytes.Buffer
	if in != nil {
		if err := json.NewEncoder(&body).Encode(in); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, c.BaseURL+path, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("serveur injoignable : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var e shop.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&e) // si le corps est illisible, le message reste vide
		if e.Error == "" {
			e.Error = resp.Status
		}
		return &APIError{Status: resp.StatusCode, Message: e.Error}
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// --- Authentification ---

func (c *Client) Register(email, password string) error {
	return c.do("POST", "/auth/register", shop.Credentials{Email: email, Password: password}, nil)
}

func (c *Client) Confirm(email, code string) error {
	return c.do("POST", "/auth/confirm", shop.CodeRequest{Email: email, Code: code}, nil)
}

func (c *Client) ResendConfirmation(email string) error {
	return c.do("POST", "/auth/resend-confirmation", shop.EmailRequest{Email: email}, nil)
}

// Login ouvre une session et garde le jeton pour les appels suivants.
func (c *Client) Login(email, password string) (shop.User, error) {
	var resp shop.LoginResponse
	if err := c.do("POST", "/auth/login", shop.Credentials{Email: email, Password: password}, &resp); err != nil {
		return shop.User{}, err
	}
	c.Token = resp.Token
	return resp.User, nil
}

// Logout ferme la session ; le jeton est oublié même si le serveur ne répond pas.
func (c *Client) Logout() error {
	err := c.do("POST", "/auth/logout", nil, nil)
	c.Token = ""
	return err
}

func (c *Client) ForgotPassword(email string) error {
	return c.do("POST", "/auth/forgot-password", shop.EmailRequest{Email: email}, nil)
}

func (c *Client) ResetPassword(email, code, password string) error {
	return c.do("POST", "/auth/reset-password", shop.ResetRequest{Email: email, Code: code, Password: password}, nil)
}

func (c *Client) Me() (shop.User, error) {
	var u shop.User
	err := c.do("GET", "/me", nil, &u)
	return u, err
}

// --- Boutique ---

// SearchProducts n'envoie que les filtres renseignés.
func (c *Client) SearchProducts(f shop.ProductFilter) ([]shop.Product, error) {
	q := url.Values{}
	texts := map[string]string{"name": f.Name, "description": f.Description, "category": f.Category}
	for key, v := range texts {
		if v != "" {
			q.Set(key, v)
		}
	}
	prices := map[string]int64{"min_ht": f.MinHT, "max_ht": f.MaxHT, "min_ttc": f.MinTTC, "max_ttc": f.MaxTTC}
	for key, v := range prices {
		if v > 0 {
			q.Set(key, strconv.FormatInt(v, 10))
		}
	}
	var products []shop.Product
	err := c.do("GET", "/products?"+q.Encode(), nil, &products)
	return products, err
}

func (c *Client) Cart() (shop.Cart, error) {
	var cart shop.Cart
	err := c.do("GET", "/cart", nil, &cart)
	return cart, err
}

func (c *Client) AddToCart(productRef string, qty int) (shop.Cart, error) {
	var cart shop.Cart
	err := c.do("POST", "/cart/items", shop.Line{ProductRef: productRef, Quantity: qty}, &cart)
	return cart, err
}

func (c *Client) SetCartQuantity(productRef string, qty int) (shop.Cart, error) {
	var cart shop.Cart
	err := c.do("PUT", "/cart/items/"+url.PathEscape(productRef), shop.QuantityRequest{Quantity: qty}, &cart)
	return cart, err
}

func (c *Client) Checkout(card shop.Card) (shop.Order, error) {
	var order shop.Order
	err := c.do("POST", "/cart/checkout", card, &order)
	return order, err
}

func (c *Client) Orders() ([]shop.Order, error) {
	var orders []shop.Order
	err := c.do("GET", "/orders", nil, &orders)
	return orders, err
}

func (c *Client) PayOrder(ref string, card shop.Card) (shop.Order, error) {
	var order shop.Order
	err := c.do("POST", "/orders/"+url.PathEscape(ref)+"/pay", card, &order)
	return order, err
}

// --- Administration ---

// AdminOrders liste les commandes ; status "" = toutes.
func (c *Client) AdminOrders(status shop.OrderStatus) ([]shop.Order, error) {
	path := "/admin/orders"
	if status != "" {
		path += "?status=" + url.QueryEscape(string(status))
	}
	var orders []shop.Order
	err := c.do("GET", path, nil, &orders)
	return orders, err
}

func (c *Client) AdminCreateOrder(userID int64, lines []shop.Line) (shop.Order, error) {
	var order shop.Order
	err := c.do("POST", "/admin/orders", shop.CreateOrderRequest{UserID: userID, Items: lines}, &order)
	return order, err
}

func (c *Client) SetOrderStatus(ref string, status shop.OrderStatus, reason string) (shop.Order, error) {
	var order shop.Order
	err := c.do("PUT", "/admin/orders/"+url.PathEscape(ref)+"/status", shop.StatusRequest{Status: status, Reason: reason}, &order)
	return order, err
}

func (c *Client) Users() ([]shop.User, error) {
	var users []shop.User
	err := c.do("GET", "/admin/users", nil, &users)
	return users, err
}

func (c *Client) CreateUser(req shop.UserRequest) (shop.User, error) {
	var u shop.User
	err := c.do("POST", "/admin/users", req, &u)
	return u, err
}

func (c *Client) UpdateUser(id int64, req shop.UserRequest) (shop.User, error) {
	var u shop.User
	err := c.do("PUT", fmt.Sprintf("/admin/users/%d", id), req, &u)
	return u, err
}

func (c *Client) ConfirmUser(id int64) error {
	return c.do("POST", fmt.Sprintf("/admin/users/%d/confirm", id), nil, nil)
}

func (c *Client) DeleteUser(id int64) error {
	return c.do("DELETE", fmt.Sprintf("/admin/users/%d", id), nil, nil)
}

func (c *Client) CreateProduct(req shop.ProductRequest) (shop.Product, error) {
	var p shop.Product
	err := c.do("POST", "/admin/products", req, &p)
	return p, err
}
