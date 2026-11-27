# Boutique CLI — Plan d'implémentation

**Objectif :** une plateforme e-commerce en ligne de commande. Une API HTTP en Go, une interface client et une interface admin (Charm), toutes deux accessibles aussi en SSH.

**Architecture :** `shop` (règles pures) → `store` (SQL avec `database/sql` sur SQLite) → `api` (`net/http`) → `client` (client HTTP Go) → `tui/customer` et `tui/admin` (Bubble Tea). Les interfaces passent toujours par l'API, en local comme en SSH (`wish`).

**Stack :** Go 1.27, bibliothèque standard, `modernc.org/sqlite`, `charm.land/{bubbletea,bubbles,huh,lipgloss,wish}/v2`.

**Spec :** `docs/specs/2026-11-27-boutique-cli-design.md` (à lire avant chaque tâche ; ce plan n'en recopie pas les règles métier).

## Contraintes globales

- Dépendances autorisées : `modernc.org/sqlite` et `charm.land/*/v2`, rien d'autre (pas de testify, pas de routeur, pas de bcrypt).
- Module Go : `boutique`. Code en anglais, textes visibles par l'utilisateur en français.
- Argent en centimes (`int64`), TVA unique de 20 %, `TTC = (HT*120+50)/100`.
- Identifiants métier : `PDT-`, `BSK-` ou `CMD-` suivi de 6 caractères `[0-9A-Z]`.
- Codes de confirmation et de réinitialisation : 6 chiffres, valables 15 min, à usage unique. Sessions : 24 h.
- Ports : API `:8080`, SSH client `:2222`, SSH admin `:2223`.
- Variables d'environnement : `BOUTIQUE_ADDR`, `BOUTIQUE_DB`, `BOUTIQUE_SMTP`, `BOUTIQUE_API`.
- Erreurs de l'API : `{"error": "<message français>"}`. Codes HTTP : voir la spec, section 4.
- Simplicité avant tout : pas d'abstraction sans deuxième utilisateur, une responsabilité par fichier.
- **`prompt.md` fait foi** : en cas de doute, on suit sa lettre.
- **100 % Go** : pas de Makefile, de script shell ni de fichier `.sql`. Les exceptions sont les chaînes SQL dans le code Go (obligatoires avec `database/sql`), le `README.md` et un `compose.yaml` **facultatif** (Mailpit, tâche 13). Les vérifications passent par `go test`, `go run` et les interfaces elles-mêmes.

## Conventions du cours (`docs/Cours.pdf`, modules 1 à 10)

Le code reste dans ce que couvre le cours, pour pouvoir être expliqué à l'oral :
- **Sont exclus** : les génériques, `context.Context` dans notre code (on utilise `db.Query`/`db.Exec`, sans les variantes `…Context`), les channels, `sync`, `//go:embed` et `reflect`. Seule exception : les goroutines `go srv.ListenAndServe()` de la tâche 13, nécessaires pour lancer trois serveurs en même temps.
- **Erreurs (module 7)** : des erreurs sentinelles `var ErrX = errors.New(...)` comparées avec `errors.Is`, et un type `shop.ValidationError{Field, Message}` reconnu avec `errors.As` (→ 400). On propage le contexte avec `fmt.Errorf("…: %w", err)`, on ne jette jamais une erreur avec `_`, et on ne loggue qu'en haut de la chaîne.
- **Interfaces (module 6)** : on les déclare **côté consommateur**, et elles sont petites. Par exemple, `api.Mailer` est déclarée dans `api` et non dans `mail`.
- **Structs (module 5)** : littéraux toujours nommés (`User{Email: …}`), récepteurs pointeur pour `Store`, `Server` et `Client`, struct tags `json:"…"`.
- **Packages (module 8)** : `cmd/` et `internal/`, et un commentaire de package (`// Package store …`) en tête de chaque paquet.
- **Tests (module 9)** : tests en table (`tests := []struct{…}`) avec des sous-tests `t.Run`, `t.Fatalf` quand la suite du test n'a plus de sens. Couverture visée sur `shop` : 100 % (`go test -cover ./internal/shop/`).
- **HTTP (module 10)** : `http.NewServeMux` avec des routes `"GET /chemin/{id}"`, `r.PathValue("id")`, `http.Server` avec `ReadTimeout`/`WriteTimeout` de 10 s et `IdleTimeout` de 30 s, `json.NewEncoder(w).Encode` / `json.NewDecoder(r.Body).Decode`, et `w.Header().Set` avant `WriteHeader`.
- Avant chaque commit : `go fmt ./... && go vet ./...`.

## Points de vigilance (Review Focus)

1. **Code réutilisé ou expiré** (confirmation ou réinitialisation) → refusé avec « code invalide ou expiré » (tests : tâches 2 et 6).
2. **Double paiement du même panier** (double Entrée) → la deuxième tentative répond 409 « le panier est vide » et une seule commande existe (tâche 5).
3. **Accès à la commande d'un autre client** (payer `CMD-…` qui ne lui appartient pas) → 404 (tâches 5 et 7).
4. **Email avec majuscules ou espaces** : `" Bob@X.fr "` et `bob@x.fr` désignent le même compte ; une deuxième inscription répond 409 (tâches 1 et 6).
5. **Saisies numériques invalides** : quantité ≤ 0 à l'ajout, ou `min_ttc=abc` → 400 et pas 500 ; `ParseEuros` accepte `12,5` et `12.50` (tâches 1 et 7).

---

### Tâche 1 : squelette du module et règles pures (`shop`)

**Fichiers :**
- Créer : `go.mod`, `.gitignore` (`boutique.db`, `.ssh/`, `/bin/`)
- Créer : `internal/shop/types.go`, `errors.go`, `money.go`, `ids.go`, `password.go`, `card.go`, `status.go`
- Tests : `internal/shop/validate_test.go`, `money_test.go`, `ids_test.go`, `password_test.go`, `card_test.go`, `status_test.go`

**Interfaces — produit :**

```go
// types.go — types du domaine, partagés tels quels par l'API (JSON) et le client
type Role string            // RoleCustomer = "customer", RoleAdmin = "admin"
type OrderStatus string     // StatusPending "pending", StatusPaid "paid", StatusShipping "shipping",
                            // StatusDelivered "delivered", StatusCancelled "cancelled"
type User struct { ID int64 `json:"id"`; Email string `json:"email"`; Role Role `json:"role"`; Confirmed bool `json:"confirmed"`; CreatedAt time.Time `json:"created_at"` }
type Product struct { Ref, Name, Description, Category string; PriceHT, PriceTTC int64 }   // json: ref,name,description,category,price_ht,price_ttc
type ProductFilter struct { Name, Description, Category string; MinHT, MaxHT, MinTTC, MaxTTC int64 } // 0 = filtre ignoré
type CartItem struct { Product Product; Quantity int }                         // json: product,quantity
type Cart struct { Ref string; Items []CartItem; TotalTTC int64 }              // Ref "" = pas de panier ; json: ref,items,total_ttc
type OrderItem struct { ProductRef, Name string; UnitPriceTTC int64; Quantity int } // json: product_ref,name,unit_price_ttc,quantity
type Order struct { Ref string; UserID int64; UserEmail, CartRef string; Status OrderStatus; CancelReason, CardLast4 string; Items []OrderItem; TotalTTC int64; CreatedAt time.Time }
type Card struct { Number, Expiry, CVC string }                                // json: number,expiry,cvc
type Line struct { ProductRef string; Quantity int }                           // json: product_ref,quantity
// Corps des requêtes et réponses
type Credentials struct { Email, Password string }
type EmailRequest struct { Email string }
type CodeRequest struct { Email, Code string }
type ResetRequest struct { Email, Code, Password string }
type LoginResponse struct { Token string; User User }
type QuantityRequest struct { Quantity int }
type CreateOrderRequest struct { UserID int64; Items []Line }                  // json: user_id,items
type StatusRequest struct { Status OrderStatus; Reason string }
type UserRequest struct { Email, Password string; Role Role }                  // Password vide = inchangé (modification)
type ProductRequest struct { Name, Description, Category string; PriceHT int64 }
type ErrorResponse struct { Error string }
```
Tous les champs JSON en `snake_case`.

```go
const VATPercent = 20
func PriceTTC(ht int64) int64
func FormatEuros(cents int64) string            // "12,50 €"
func ParseEuros(s string) (int64, error)        // "12,50" | "12.5" | "12" → centimes ; négatif ou >2 décimales → erreur
const PrefixProduct, PrefixCart, PrefixOrder = "PDT", "BSK", "CMD"
func NewRef(prefix string) string               // crypto/rand
func NewCode() string                           // 6 chiffres
func NewToken() string                          // 32 octets en hex
func NormalizeEmail(s string) string            // TrimSpace + ToLower
func ValidateEmail(s string) error              // net/mail.ParseAddress, l'adresse doit être nue
func ValidatePassword(s string) error           // >= 8 caractères
func HashPassword(pw string) (string, error)    // "pbkdf2$600000$<sel hex>$<hash hex>", sha256, clé de 32 octets
func CheckPassword(hash, pw string) bool        // subtle.ConstantTimeCompare
func ValidateCard(c Card, now time.Time) error
func Last4(number string) string                // les 4 derniers chiffres, espaces ignorés
func CanTransition(from, to OrderStatus) bool   // une seule map[OrderStatus][]OrderStatus (table de la spec)
func (s OrderStatus) Label() string             // "en attente", "payé", "en cours de livraison", "livré", "annulé"
func (s OrderStatus) Valid() bool
```
Erreurs de validation (`errors.go`, comme le `ValidationError` du module 7 du cours) :

```go
type ValidationError struct { Field, Message string }
func (e ValidationError) Error() string   // renvoie Message (déjà en français, affiché tel quel à l'utilisateur)
```
Field et Message utilisés :
- `email` : « email invalide »
- `password` : « le mot de passe doit faire au moins 8 caractères »
- `card_number` : « numéro de carte invalide »
- `card_expiry` : « date d'expiration invalide (MM/AA) » ou « carte expirée »
- `card_cvc` : « CVC invalide »
- `amount` : « montant invalide »

L'API reconnaît ce type avec `errors.As`, et toute `ValidationError` donne un 400. Aucun handler n'a donc à choisir le code HTTP d'une erreur de saisie.

- [ ] **Étape 1 : initialiser le projet**

```bash
cd /Users/massinissabencherif/Desktop/go && git init && go mod init boutique
```
Fixer `go 1.27` dans `go.mod`.

- [ ] **Étape 2 : écrire les tests qui doivent échouer**

```go
// Le modèle à suivre pour tous les tests du projet : une table et un t.Run par cas (module 9 du cours).
func TestPriceTTC(t *testing.T) {
	tests := []struct {
		name    string
		ht, ttc int64
	}{
		{"prix rond", 1000, 1200},
		{"arrondi", 999, 1199},
		{"1 centime", 1, 1},
		{"gratuit", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PriceTTC(tt.ht); got != tt.ttc {
				t.Errorf("PriceTTC(%d) = %d ; attendu %d", tt.ht, got, tt.ttc)
			}
		})
	}
}
```
Les autres tests suivent le même modèle, avec ces cas :

| Test | Cas qui passent | Cas en erreur (`ValidationError`, champ `Field`) |
|---|---|---|
| `TestFormatEuros` | 1250→`"12,50 €"`, 5→`"0,05 €"`, 123456→`"1234,56 €"` | — |
| `TestParseEuros` | `"12,50"`→1250, `"12.5"`→1250, `"12"`→1200, `" 0,99 "`→99 | `"abc"`, `"-1"`, `"1,234"`, `""` → `amount` |
| `TestNewRef` | regexp `^PDT-[0-9A-Z]{6}$` ; 100 appels → au moins 99 distincts | — |
| `TestNewCode` | regexp `^[0-9]{6}$` | — |
| `TestNormalizeEmail` | `"  Bob@X.fr "`→`"bob@x.fr"` | — |
| `TestValidateEmail` | `"bob@x.fr"` | `"bob"`, `"Bob <bob@x.fr>"` → `email` |
| `TestValidatePassword` | `"12345678"` | `"1234567"` → `password` |
| `TestPassword` | `CheckPassword(h,"secret123")` vrai ; `h` commence par `pbkdf2$600000$` ; deux hachages du même mot de passe diffèrent | `CheckPassword(h,"wrong")` faux |
| `TestValidateCard` (now = 27/11/2026) | `{"4242 4242 4242 4242","11/26","123"}` (valable jusqu'à la fin du mois) ; `Last4` → `"4242"` | `"4242424242424241"` (Luhn), `"4242"` → `card_number` ; `"10/26"` (expirée), `"13/27"`, `"1/27"`, `"1127"` → `card_expiry` ; `"12"`, `"12a"` → `card_cvc` |
| `TestCanTransition` | pending→paid, pending→cancelled, paid→shipping, paid→cancelled, shipping→delivered | faux : pending→shipping, shipping→cancelled, delivered→cancelled, cancelled→paid, paid→paid |

Pour une erreur attendue : `var ve ValidationError; if !errors.As(err, &ve) || ve.Field != tt.field { t.Errorf(…) }`.

- [ ] **Étape 3 : lancer les tests pour vérifier qu'ils échouent** — `go test ./internal/shop/` → FAIL (symboles non définis)

- [ ] **Étape 4 : implémenter les fichiers listés ci-dessus**

- [ ] **Étape 5 : lancer les tests pour vérifier qu'ils passent** — `go test -cover ./internal/shop/` → `ok … coverage: 100.0% of statements`

- [ ] **Étape 6 : commit** — `git add -A && git commit -m "feat(shop): domain types and pure business rules"`

---

### Tâche 2 : base de données, utilisateurs, codes et sessions (`store`)

**Fichiers :**
- Créer : `internal/store/schema.go`, `store.go`, `users.go`
- Tests : `internal/store/store_test.go` (contient le helper `newTestStore`), `users_test.go`

**Schéma (`schema.go` : une constante Go `schema` qui contient le SQL entre backquotes ; toutes les tables dès cette tâche) :**

```sql
CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('customer','admin')), confirmed INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE IF NOT EXISTS codes (user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  purpose TEXT NOT NULL, code TEXT NOT NULL, expires_at TIMESTAMP NOT NULL, PRIMARY KEY (user_id, purpose));
CREATE TABLE IF NOT EXISTS sessions (token TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at TIMESTAMP NOT NULL);
CREATE TABLE IF NOT EXISTS products (id INTEGER PRIMARY KEY, ref TEXT NOT NULL UNIQUE, name TEXT NOT NULL,
  description TEXT NOT NULL, category TEXT NOT NULL, price_ht INTEGER NOT NULL CHECK (price_ht >= 0),
  price_ttc INTEGER NOT NULL, created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE IF NOT EXISTS carts (id INTEGER PRIMARY KEY, ref TEXT NOT NULL UNIQUE,
  user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE);
CREATE TABLE IF NOT EXISTS cart_items (cart_id INTEGER NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
  product_id INTEGER NOT NULL REFERENCES products(id), quantity INTEGER NOT NULL CHECK (quantity > 0),
  PRIMARY KEY (cart_id, product_id));
CREATE TABLE IF NOT EXISTS orders (id INTEGER PRIMARY KEY, ref TEXT NOT NULL UNIQUE,
  user_id INTEGER REFERENCES users(id) ON DELETE SET NULL, user_email TEXT NOT NULL, cart_ref TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('pending','paid','shipping','delivered','cancelled')),
  cancel_reason TEXT NOT NULL DEFAULT '', card_last4 TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP);
CREATE TABLE IF NOT EXISTS order_items (order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  product_ref TEXT NOT NULL, name TEXT NOT NULL, unit_price_ttc INTEGER NOT NULL, quantity INTEGER NOT NULL CHECK (quantity > 0),
  PRIMARY KEY (order_id, product_ref));
```

**Interfaces — produit :**

```go
type Store struct { db *sql.DB }
func Open(path string) (*Store, error)  // DSN "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)",
                                        // db.SetMaxOpenConns(1) (SQLite : un seul écrivain, ce qui évite SQLITE_BUSY), puis db.Exec(schema)
func (s *Store) Close() error
const PurposeConfirm, PurposeReset = "confirm", "reset"
var ErrNotFound      = errors.New("introuvable")
var ErrEmailTaken    = errors.New("cet email est déjà utilisé")
var ErrInvalidCode   = errors.New("code invalide ou expiré")
var ErrEmptyCart     = errors.New("le panier est vide")
var ErrNoItems       = errors.New("la commande doit contenir au moins un produit")
var ErrBadTransition = errors.New("changement de statut impossible")
var ErrReasonRequired = errors.New("une raison est obligatoire pour annuler")
func isUnique(err error) bool          // strings.Contains(err.Error(), "UNIQUE constraint failed")

func (s *Store) CreateUser(email, passwordHash string, role shop.Role, confirmed bool) (shop.User, error) // ErrEmailTaken
func (s *Store) UserByEmail(email string) (shop.User, string, error) // 2e retour = hash ; ErrNotFound
func (s *Store) UserByID(id int64) (shop.User, error)
func (s *Store) ListUsers() ([]shop.User, error)            // ORDER BY id
func (s *Store) UpdateUser(id int64, email string, role shop.Role) error // ErrNotFound, ErrEmailTaken
func (s *Store) SetPassword(id int64, hash string) error
func (s *Store) ConfirmUser(id int64) error
func (s *Store) DeleteUser(id int64) error                // ErrNotFound ; les commandes restent (user_id → NULL, user_email conservé)
func (s *Store) SaveCode(userID int64, purpose, code string, expiresAt time.Time) error // remplace l'ancien code (INSERT … ON CONFLICT DO UPDATE)
func (s *Store) UseCode(userID int64, purpose, code string, now time.Time) error // vérifie puis supprime ; ErrInvalidCode
func (s *Store) CreateSession(token string, userID int64, expiresAt time.Time) error
func (s *Store) SessionUser(token string, now time.Time) (shop.User, error) // expirée ou inconnue → ErrNotFound
func (s *Store) DeleteSession(token string) error
func (s *Store) DeleteSessions(userID int64) error
```
Les heures sont stockées en UTC. **Attention** : avec `SetMaxOpenConns(1)`, appeler `s.db` à l'intérieur d'une transaction bloque le programme (la seule connexion est déjà occupée). Dans une transaction, on passe toujours par `tx`, d'où l'interface `querier` de la tâche 5.

- [ ] **Étape 1 : écrire les tests qui doivent échouer**

```go
func newTestStore(t *testing.T) *Store // Open(filepath.Join(t.TempDir(), "test.db")), t.Cleanup(Close)

func TestCreateUserDuplicateEmail(t *testing.T)   // 2e CreateUser avec le même email → errors.Is(err, ErrEmailTaken)
func TestUserByEmail(t *testing.T)                // renvoie le hash enregistré ; email inconnu → ErrNotFound
func TestUseCode(t *testing.T) {
	// SaveCode(u, PurposeConfirm, "123456", now+15min)
	// UseCode(…, "000000", now) → ErrInvalidCode ; UseCode(…, "123456", now) → nil ; une 2e fois → ErrInvalidCode
	// SaveCode puis UseCode à now+16min → ErrInvalidCode
	// un code PurposeReset n'est pas accepté pour PurposeConfirm
}
func TestSessions(t *testing.T) {
	// SessionUser(token, now) → l'utilisateur ; à now+25h → ErrNotFound
	// DeleteSessions(userID) → SessionUser → ErrNotFound
}
func TestUpdateConfirmDeleteUser(t *testing.T) {
	// UpdateUser change l'email et le rôle ; ConfirmUser → Confirmed=true ; ListUsers renvoie 2 utilisateurs
	// DeleteUser (sans commande) → UserByID → ErrNotFound, et sa session a disparu (cascade)
}
```

- [ ] **Étape 2 : vérifier qu'ils échouent** — `go test ./internal/store/` → FAIL

- [ ] **Étape 3 : implémenter** — `go get modernc.org/sqlite@latest` ; import `_ "modernc.org/sqlite"` (le driver s'appelle `sqlite`)

- [ ] **Étape 4 : vérifier qu'ils passent** — `go test ./internal/store/` → `ok`

- [ ] **Étape 5 : commit** — `feat(store): sqlite schema, users, codes, sessions`

---

### Tâche 3 : produits et recherche (`store`)

**Fichiers :** créer `internal/store/products.go`, `internal/store/refs.go` ; test `internal/store/products_test.go`

**Interfaces :**
- Utilise : `shop.NewRef`, `shop.PriceTTC`, `isUnique`
- Produit :

```go
// refs.go — tire une référence et réessaie (5 fois au plus) tant que insert échoue sur une contrainte UNIQUE
func withNewRef(prefix string, insert func(ref string) error) (string, error)

func (s *Store) CreateProduct(req shop.ProductRequest) (shop.Product, error) // calcule PriceTTC à l'insertion
func (s *Store) ProductByRef(ref string) (shop.Product, error)              // ErrNotFound
func (s *Store) SearchProducts(f shop.ProductFilter) ([]shop.Product, error)
```
`SearchProducts` part de `WHERE 1=1` et ajoute une condition par filtre non vide : `name LIKE ?` et `description LIKE ?` avec `"%"+v+"%"` (le `LIKE` de SQLite ignore déjà la casse en ASCII), `category = ?`, puis `price_ht >= ?` / `<= ?` et `price_ttc >= ?` / `<= ?`. Tri `ORDER BY name`.

- [ ] **Étape 1 : écrire le test qui doit échouer**

```go
func TestSearchProducts(t *testing.T) {
	// Créer : Clavier (desc "clavier mécanique", Informatique, HT 4999 → TTC 5999)
	//         Souris  (desc "sans fil",          Informatique, HT 1999 → TTC 2399)
	//         Café    (desc "grains",            Épicerie,     HT 899  → TTC 1079)
	// ref → ^PDT-[0-9A-Z]{6}$
	cases := []struct{ f shop.ProductFilter; want []string }{
		{shop.ProductFilter{}, []string{"Café", "Clavier", "Souris"}},
		{shop.ProductFilter{Name: "CLAV"}, []string{"Clavier"}},
		{shop.ProductFilter{Description: "fil"}, []string{"Souris"}},
		{shop.ProductFilter{Category: "Informatique"}, []string{"Clavier", "Souris"}},
		{shop.ProductFilter{MaxHT: 2000}, []string{"Café", "Souris"}},
		{shop.ProductFilter{MinTTC: 2400}, []string{"Clavier"}}, // Souris : 2399 TTC
		{shop.ProductFilter{Category: "Informatique", MaxTTC: 3000}, []string{"Souris"}},
	}
	// comparer les noms obtenus avec want
}
func TestProductByRefNotFound(t *testing.T) // "PDT-XXXXXX" → ErrNotFound
```

- [ ] **Étape 2 : vérifier qu'il échoue** — `go test ./internal/store/ -run Product` → FAIL
- [ ] **Étape 3 : implémenter**
- [ ] **Étape 4 : vérifier qu'il passe** — `go test ./internal/store/` → `ok`
- [ ] **Étape 5 : commit** — `feat(store): products and search`

---

### Tâche 4 : panier (`store`)

**Fichiers :** créer `internal/store/cart.go` ; test `internal/store/cart_test.go`

**Interfaces — produit :**

```go
func (s *Store) Cart(userID int64) (shop.Cart, error)  // pas de panier → shop.Cart{} (Ref "") sans erreur ; TotalTTC = Σ price_ttc×qty
func (s *Store) AddToCart(userID int64, productRef string, qty int) error
	// transaction : produit inconnu → ErrNotFound ; crée le panier (withNewRef(PrefixCart)) s'il n'existe pas ;
	// INSERT … ON CONFLICT(cart_id, product_id) DO UPDATE SET quantity = quantity + excluded.quantity
func (s *Store) SetCartQuantity(userID int64, productRef string, qty int) error
	// qty == 0 → DELETE de la ligne ; ligne absente → ErrNotFound
```
La validation `qty > 0` (ou `qty >= 0` pour Set) se fait dans l'API ; la contrainte `CHECK` de la table sert de dernier filet.

- [ ] **Étape 1 : écrire les tests qui doivent échouer**

```go
func TestAddToCartAccumulates(t *testing.T) {
	// AddToCart(u, souris, 2) puis AddToCart(u, souris, 1) → 1 ligne, Quantity 3, TotalTTC 3*2399 ; Ref ^BSK-
	// AddToCart(u, "PDT-XXXXXX", 1) → ErrNotFound
	// Cart d'un autre utilisateur → Ref "" et aucun article
}
func TestSetCartQuantity(t *testing.T) {
	// Set(souris, 5) → Quantity 5 ; Set(souris, 0) → Items vide ; Set(clavier non présent, 2) → ErrNotFound
}
```

- [ ] **Étape 2 : vérifier qu'ils échouent** · **Étape 3 : implémenter** · **Étape 4 : `go test ./internal/store/` → `ok`**
- [ ] **Étape 5 : commit** — `feat(store): persistent cart`

---

### Tâche 5 : commandes (`store`)

**Fichiers :** créer `internal/store/orders.go` ; test `internal/store/orders_test.go`

**Interfaces — produit :**

```go
func (s *Store) Checkout(userID int64, cardLast4 string) (shop.Order, error)
	// UNE transaction : lit le panier (vide ou absent → ErrEmptyCart) ; crée la commande (withNewRef(PrefixOrder)),
	// status 'paid', cart_ref = ref du panier ; copie chaque ligne (ref, nom, price_ttc, qty) dans order_items ;
	// supprime le panier (DELETE FROM carts → cascade sur les lignes)
func (s *Store) CreateOrder(userID int64, lines []shop.Line) (shop.Order, error)
	// admin : utilisateur inconnu ou produit inconnu → ErrNotFound ; lines vide → ErrNoItems ;
	// une même ref en double → quantités additionnées ; status 'pending', cart_ref ''
func (s *Store) PayOrder(userID int64, ref, cardLast4 string) (shop.Order, error)
	// commande d'un autre utilisateur → ErrNotFound ; status != pending → ErrBadTransition ; sinon 'paid' + card_last4
func (s *Store) UserOrders(userID int64) ([]shop.Order, error) // les plus récentes d'abord
func (s *Store) Orders(status shop.OrderStatus) ([]shop.Order, error) // "" = toutes ; UserEmail lu dans la colonne copiée à la création
func (s *Store) SetOrderStatus(ref string, to shop.OrderStatus, reason string) (shop.Order, error)
	// transaction : lire le statut ; !shop.CanTransition → ErrBadTransition ;
	// to == cancelled && TrimSpace(reason) == "" → ErrReasonRequired ; enregistrer cancel_reason
func (s *Store) orderByRef(q querier, ref string) (shop.Order, error) // charge aussi les articles
type querier interface { QueryRow(query string, args ...any) *sql.Row; Query(query string, args ...any) (*sql.Rows, error); Exec(query string, args ...any) (sql.Result, error) } // satisfaite par *sql.DB et *sql.Tx
```
À la création (`Checkout` comme `CreateOrder`), on copie l’email du client dans `orders.user_email` : la commande reste lisible même si le compte est supprimé plus tard. Pour lister, on lit les commandes puis les articles de chacune. C'est plus simple qu'une jointure, et largement assez rapide pour une application en ligne de commande.

- [ ] **Étape 1 : écrire les tests qui doivent échouer**

```go
func TestCheckout(t *testing.T) {
	// panier : souris ×2, clavier ×1 → Checkout(u, "4242")
	// Ref ^CMD- ; Status paid ; CardLast4 "4242" ; CartRef == l'ancienne ref du panier ; 2 articles ; TotalTTC 2*2399+5999
	// Cart(u).Ref == "" (panier supprimé)
	// 2e Checkout → ErrEmptyCart, et UserOrders(u) a toujours 1 commande   ← point de vigilance n°2
}
func TestCreateOrderAndPay(t *testing.T) {
	// CreateOrder(u, [{souris,1},{souris,2}]) → pending, 1 article de quantité 3
	// CreateOrder(u, nil) → ErrNoItems ; CreateOrder(999, …) → ErrNotFound
	// PayOrder(autreUser, ref, "1111") → ErrNotFound                     ← point de vigilance n°3
	// PayOrder(u, ref, "4242") → paid ; une 2e fois → ErrBadTransition
}
func TestSetOrderStatus(t *testing.T) {
	// paid → delivered → ErrBadTransition ; paid → cancelled avec reason "  " → ErrReasonRequired
	// paid → cancelled avec "rupture" → CancelReason "rupture" ; Orders("cancelled") renvoie 1 commande avec UserEmail
}
func TestDeleteUserKeepsOrders(t *testing.T) // après un Checkout, DeleteUser → nil ; Orders("") contient toujours la commande, avec UserEmail d'origine et UserID 0
```

- [ ] **Étape 2 : vérifier qu'ils échouent** · **Étape 3 : implémenter** · **Étape 4 : `go test ./internal/store/` → `ok`**
- [ ] **Étape 5 : commit** — `feat(store): orders, checkout and status transitions`

---

### Tâche 6 : emails, socle de l'API et authentification

**Fichiers :**
- Créer : `internal/mail/mail.go`
- Créer : `internal/api/server.go` (struct, routes, `Handler`), `internal/api/respond.go` (JSON et erreurs), `internal/api/auth.go`
- Tests : `internal/api/api_test.go` (helpers), `internal/api/auth_test.go`

**Interfaces — produit :**

```go
// mail — deux types concrets ; aucune interface ici (le cours la place côté consommateur)
type SMTP struct { Addr, From string }   // Send : net/smtp.SendMail(Addr, nil, From, …) vers un serveur SMTP existant
type Log struct{}                        // Send : log.Printf("[mail] à %s — %s\n%s", …)
func (m SMTP) Send(to, subject, body string) error
func (m Log) Send(to, subject, body string) error

// api
type Mailer interface { Send(to, subject, body string) error }   // satisfaite implicitement par mail.SMTP, mail.Log et le fakeMail des tests
type Server struct { Store *store.Store; Mail Mailer; Now func() time.Time }
func (s *Server) Handler() http.Handler  // http.NewServeMux() avec des routes "POST /auth/login", etc.
func readJSON(r *http.Request, v any) error
func writeJSON(w http.ResponseWriter, status int, v any)
func writeError(w http.ResponseWriter, status int, msg string)
func fail(w http.ResponseWriter, err error)
	// un seul switch, l'endroit unique où une erreur devient un code HTTP :
	// errors.As(err, &shop.ValidationError{})→400 ; errors.Is : ErrNotFound→404 ;
	// ErrEmailTaken, ErrBadTransition, ErrEmptyCart→409 ;
	// ErrInvalidCode, ErrReasonRequired, ErrNoItems→400 ; sinon 500 avec log et le message « erreur interne »
type userHandler func(w http.ResponseWriter, r *http.Request, u shop.User)
func (s *Server) auth(h userHandler) http.HandlerFunc   // Bearer absent ou invalide → 401 « connexion requise »
func (s *Server) admin(h userHandler) http.HandlerFunc  // auth + rôle admin, sinon 403 « réservé aux administrateurs »
```
Routes de cette tâche : `/auth/register`, `/auth/confirm`, `/auth/resend-confirmation`, `/auth/login`, `/auth/forgot-password`, `/auth/reset-password`, `/auth/logout`, `GET /me`. Les règles métier sont dans la spec, section 3, « Authentification ». Points précis :
- Chaque handler commence par `shop.NormalizeEmail`.
- Email du code : sujet « Votre code Boutique », corps contenant le code.
- Login : email inconnu ou mauvais mot de passe → 401 « email ou mot de passe incorrect » (même message dans les deux cas). Compte non confirmé → 403 « compte non confirmé ».
- `forgot-password` répond toujours 204. `resend-confirmation` sur un compte déjà confirmé ou inconnu répond aussi 204, sans envoyer d'email.
- `reset-password` : `UseCode`, puis `SetPassword`, puis `DeleteSessions`.

- [ ] **Étape 1 : écrire les tests qui doivent échouer**

```go
type fakeMail struct{ last map[string]string } // to → body
func (f *fakeMail) code(t *testing.T, to string) string         // extrait \d{6} du dernier email envoyé à `to`
func newTestAPI(t *testing.T) (*httptest.Server, *Server, *fakeMail) // store temporaire ; Now = horloge modifiable dans le test
func call(t *testing.T, srv *httptest.Server, method, path, token string, body, out any) int // renvoie le code HTTP
func signup(t *testing.T, srv *httptest.Server, fm *fakeMail, email string) (token string)   // inscription + confirmation + connexion

func TestRegisterConfirmLogin(t *testing.T) {
	// register {" Bob@X.fr ","secret123"} → 201
	// login bob@x.fr avant confirmation → 403
	// confirm avec un mauvais code → 400 ; avec fm.code → 204 ; GET /me avec le jeton du login → 200, email "bob@x.fr"
	// GET /me sans jeton → 401
}
func TestRegisterValidation(t *testing.T) {
	// email "bob" → 400 ; mot de passe "1234567" → 400 ; 2e inscription avec "BOB@x.fr" → 409   ← point de vigilance n°4
}
func TestExpiredConfirmationCode(t *testing.T) {
	// register ; Now += 16 min ; confirm → 400 ; resend-confirmation → nouveau code → confirm → 204   ← point de vigilance n°1
}
func TestForgotAndResetPassword(t *testing.T) {
	// forgot "inconnu@x.fr" → 204 et aucun email
	// signup → jeton A ; forgot → code ; reset {code, "nouveau123"} → 204
	// GET /me avec A → 401 ; login avec l'ancien mot de passe → 401 ; avec "nouveau123" → 200
	// reset avec le même code → 400                                                        ← point de vigilance n°1
}
func TestLogout(t *testing.T) // logout → 204 ; /me avec le même jeton → 401
```

- [ ] **Étape 2 : vérifier qu'ils échouent** — `go test ./internal/api/` → FAIL
- [ ] **Étape 3 : implémenter `mail` puis `api`**
- [ ] **Étape 4 : vérifier qu'ils passent** — `go test ./internal/...` → `ok`
- [ ] **Étape 5 : commit** — `feat(api): http server, auth flows, mail`

---

### Tâche 7 : routes client de l'API (produits, panier, paiement, commandes)

**Fichiers :** créer `internal/api/shop.go` ; test `internal/api/shop_test.go`

**Interfaces :**
- Utilise : les méthodes `store` des tâches 3 à 5, `shop.ValidateCard` et `shop.Last4`
- Produit : `GET /products`, `GET /cart`, `POST /cart/items`, `PUT /cart/items/{ref}`, `POST /cart/checkout`, `GET /orders`, `POST /orders/{ref}/pay` (tous via `s.auth`)

Règles :
- `GET /products` lit les filtres avec `parseCents(q url.Values, key string) (int64, error)` : valeur absente → 0 ; sinon `strconv.ParseInt` ≥ 0, et une erreur donne 400 « filtre de prix invalide ».
- `POST /cart/items` : quantité ≤ 0 → 400 « quantité invalide ». `PUT` : quantité < 0 → 400.
- Les deux paiements valident la carte avec `ValidateCard(card, s.Now())` (une erreur part dans `fail`, ce qui donne 400 car c'est une `ValidationError`), puis appellent le store avec `Last4`.
- Les erreurs de saisie de cette tâche (`parseCents`, quantité) sont aussi des `shop.ValidationError` (champs `price` et `quantity`), envoyées à `fail` comme les autres.
- `checkout` répond 201. Une liste vide est renvoyée en `[]`, jamais en `null`.

- [ ] **Étape 1 : écrire les tests qui doivent échouer**

```go
// helper : seedProduct(t, srv *Server, name, cat string, ht int64) shop.Product — passe directement par le store
func TestShoppingFlow(t *testing.T) {
	// GET /products?category=Informatique&max_ttc=3000 → [Souris]
	// POST /cart/items {souris,2} → Cart avec Quantity 2 ; PUT /cart/items/{souris} {5} → 5 ; PUT {0} → panier sans article
	// POST /cart/items {souris,1} ; checkout avec Expiry "10/26" (Now = 27/11/2026) → 400 « carte expirée »
	// checkout avec une carte valide → 201, Status paid, CardLast4 "4242" ; 2e checkout → 409   ← point de vigilance n°2
	// GET /orders → 1 commande
}
func TestShopBadInputs(t *testing.T) {
	// POST /cart/items quantity 0 → 400 ; quantity -3 → 400 ; product_ref inconnu → 404
	// GET /products?min_ttc=abc → 400 ; ?min_ht=-5 → 400                                        ← point de vigilance n°5
}
func TestCannotPayOtherUsersOrder(t *testing.T) {
	// commande pending d'Alice (créée via srv.Store.CreateOrder) ; Bob : POST /orders/{ref}/pay → 404 ;
	// Alice → 200 paid ; GET /orders de Bob → []                                                 ← point de vigilance n°3
}
```

- [ ] **Étape 2 : vérifier qu'ils échouent** · **Étape 3 : implémenter** · **Étape 4 : `go test ./internal/api/` → `ok`**
- [ ] **Étape 5 : commit** — `feat(api): products, cart, checkout and orders`

---

### Tâche 8 : routes admin de l'API

**Fichiers :** créer `internal/api/admin.go` ; test `internal/api/admin_test.go`

**Interfaces — produit (toutes via `s.admin`) :** `GET /admin/orders?status=`, `POST /admin/orders`, `PUT /admin/orders/{ref}/status`, `GET /admin/users`, `POST /admin/users`, `PUT /admin/users/{id}`, `POST /admin/users/{id}/confirm`, `DELETE /admin/users/{id}`, `POST /admin/products`.

Règles :
- Le paramètre `{id}` est lu avec `strconv.ParseInt` ; une erreur donne 404.
- `status` inconnu (`!Valid()`) → 400 « statut invalide ».
- Création d'utilisateur : `ValidateEmail`, `ValidatePassword` et rôle valide, sinon 400. Le compte est créé confirmé.
- Modification : même validation, mais le mot de passe n'est validé et changé (avec `DeleteSessions`) que s'il n'est pas vide.
- Produit : nom et catégorie non vides, `PriceHT >= 0`, sinon 400.

- [ ] **Étape 1 : écrire les tests qui doivent échouer**

```go
// helper : adminToken(t, srv) — CreateUser(role admin, confirmed) via le store, puis login
func TestAdminForbiddenForCustomer(t *testing.T) // jeton client sur GET /admin/users → 403 ; sans jeton → 401
func TestAdminUsers(t *testing.T) {
	// POST {carole@x.fr, secret123, customer} → 201, Confirmed true ; carole peut se connecter
	// PUT {email carole2@x.fr, role admin, password ""} → 200 ; l'ancien mot de passe marche toujours
	// POST /admin/users/{id}/confirm d'un compte inscrit mais non confirmé → 204, puis login → 200
	// DELETE d'un utilisateur avec commande → 204, et la commande reste dans GET /admin/orders avec son email ; id "abc" → 404
}
func TestAdminOrders(t *testing.T) {
	// POST /admin/products {Clavier, Informatique, 4999} → 201, PriceTTC 5999, Ref ^PDT-
	// POST /admin/orders {user_id: bob, items:[{clavier,2}]} → 201 pending ; le client bob la voit dans GET /orders
	// PUT status {shipping} → 409 ; {cancelled, ""} → 400 ; {paid} → 200 ; GET /admin/orders?status=paid → 1
	// {status "foo"} → 400
}
```

- [ ] **Étape 2 : vérifier qu'ils échouent** · **Étape 3 : implémenter** · **Étape 4 : `go test ./internal/api/` → `ok`**
- [ ] **Étape 5 : commit** — `feat(api): admin routes`

---

### Tâche 9 : client HTTP Go et binaire serveur (API seule)

**Fichiers :**
- Créer : `internal/client/client.go` ; test `internal/client/client_test.go`
- Créer : `cmd/server/main.go`

**Interfaces — produit :**

```go
type APIError struct { Status int; Message string }
func (e *APIError) Error() string                                 // Message
type Client struct { BaseURL, Token string; http *http.Client }   // http.Client avec Timeout 10 s
func New(baseURL string) *Client
func (c *Client) do(method, path string, in, out any) error       // JSON ; status >= 400 → *APIError à partir de ErrorResponse

func (c *Client) Register(email, password string) error
func (c *Client) Confirm(email, code string) error
func (c *Client) ResendConfirmation(email string) error
func (c *Client) Login(email, password string) (shop.User, error) // enregistre c.Token
func (c *Client) Logout() error                                    // vide c.Token
func (c *Client) ForgotPassword(email string) error
func (c *Client) ResetPassword(email, code, password string) error
func (c *Client) Me() (shop.User, error)
func (c *Client) SearchProducts(f shop.ProductFilter) ([]shop.Product, error) // n'envoie que les filtres non nuls
func (c *Client) Cart() (shop.Cart, error)
func (c *Client) AddToCart(productRef string, qty int) (shop.Cart, error)
func (c *Client) SetCartQuantity(productRef string, qty int) (shop.Cart, error)
func (c *Client) Checkout(card shop.Card) (shop.Order, error)
func (c *Client) Orders() ([]shop.Order, error)
func (c *Client) PayOrder(ref string, card shop.Card) (shop.Order, error)
func (c *Client) AdminOrders(status shop.OrderStatus) ([]shop.Order, error)
func (c *Client) AdminCreateOrder(userID int64, lines []shop.Line) (shop.Order, error)
func (c *Client) SetOrderStatus(ref string, status shop.OrderStatus, reason string) (shop.Order, error)
func (c *Client) Users() ([]shop.User, error)
func (c *Client) CreateUser(req shop.UserRequest) (shop.User, error)
func (c *Client) UpdateUser(id int64, req shop.UserRequest) (shop.User, error)
func (c *Client) ConfirmUser(id int64) error
func (c *Client) DeleteUser(id int64) error
func (c *Client) CreateProduct(req shop.ProductRequest) (shop.Product, error)
```

`cmd/server/main.go` :
- Lit `BOUTIQUE_ADDR`, `BOUTIQUE_DB` et `BOUTIQUE_SMTP` (avec les valeurs par défaut de la spec), via `env(key, def string) string`.
- `server create-admin <email> <mdp>` : valide les deux valeurs, hache le mot de passe, appelle `CreateUser(role admin, confirmed)`, affiche « admin créé » et quitte.
- Choisit l'envoi des emails : `BOUTIQUE_SMTP` vide → `mail.Log{}`, sinon `mail.SMTP{Addr: …, From: "boutique@localhost"}`. Comme `api.Mailer` est une interface, `main` est le seul endroit qui fait ce choix.
- Sinon, il lance `&http.Server{Addr, Handler, ReadTimeout: 10 s, WriteTimeout: 10 s, IdleTimeout: 30 s}` avec `log.Fatal(srv.ListenAndServe())`, exactement comme le module 10 du cours. Le SSH arrive à la tâche 13.

- [ ] **Étape 1 : écrire le test qui doit échouer**

```go
func TestClientEndToEnd(t *testing.T) {
	// httptest.NewServer(api.Server{Store temporaire, Mail: fake, Now: time.Now}.Handler())
	// Register → Confirm(code du fake) → Login → Me().Email
	// produit seedé via le store ; SearchProducts({Name:"sour"}) → 1 ; AddToCart → Cart.TotalTTC ; Checkout → Status paid ; Orders → 1
	// Login avec un mauvais mot de passe → errors.As(err, &apiErr), apiErr.Status 401, Message « email ou mot de passe incorrect »
}
```
Le fake mail est recopié dans ce test : 10 lignes, plutôt qu'exporter un helper de test depuis `api`.

- [ ] **Étape 2 : vérifier qu'il échoue** · **Étape 3 : implémenter le client et `cmd/server`**
- [ ] **Étape 4 : vérifier**
  - `go test ./...` → tout `ok`
  - `go run ./cmd/server create-admin admin@boutique.fr admin1234` → « admin créé »
  - `go run ./cmd/server` → log « API démarrée sur :8080 ». Le serveur réel n'est testé de bout en bout que par `TestClientEndToEnd` à ce stade ; les interfaces s'en chargent à partir de la tâche 10.
- [ ] **Étape 5 : commit** — `feat: go api client and server binary`

---

### Tâche 10 : socle des interfaces et authentification côté client

Les interfaces ne sont pas testées automatiquement : le seul outil de test Charm (`teatest`) est dans `x/exp`, hors périmètre. On vérifie en compilant (`go vet`) puis en suivant un scénario manuel. Toute la logique testable est déjà dans `shop`, `store`, `api` et `client`.

**Fichiers :**
- Créer : `internal/tui/app.go`, `internal/tui/styles.go`
- Créer : `internal/tui/customer/customer.go`, `welcome.go`, `auth.go`
- Créer : `cmd/client/main.go`

**Interfaces — produit (`internal/tui`) :**

```go
// app.go — le modèle racine, qui affiche toujours un seul écran à la fois
type Navigate struct{ To tea.Model }          // message : « change d'écran »
func GoTo(m tea.Model) tea.Cmd                // renvoie Navigate{m}
type App struct { screen tea.Model; width, height int }
func NewApp(first tea.Model) App
	// Update : ctrl+c → tea.Quit ; Navigate → screen = To, puis renvoie To.Init() et la dernière tea.WindowSizeMsg ;
	// tea.WindowSizeMsg → mémorisée et transmise ; tout le reste → transmis à l'écran courant
// styles.go
var Title, Subtle, ErrorStyle, Success, Help lipgloss.Style
func Page(title, body, help string, err error) tea.View   // mise en page commune : titre, contenu, erreur en rouge, aide en bas
func NewTable(cols []table.Column, rows []table.Row) table.Model
```

**`customer` :**
- `func New(c *client.Client) tea.Model` renvoie `tui.NewApp(newWelcome(c))`.
- `welcome.go` : un formulaire `huh.NewSelect` avec Se connecter / S'inscrire / Confirmer mon compte / Mot de passe oublié / Quitter.
- `auth.go` : un seul type `authScreen`, paramétré par un `mode` (login, register, confirm, forgot, reset). Il contient un formulaire `huh` avec les champs du mode (mot de passe en `EchoModePassword`). Quand le formulaire est terminé, il lance une commande (voir l’encadré ci-dessous) qui appelle la méthode du client correspondante. En cas de succès :
  - register → écran confirm (message « un code vous a été envoyé par email ») ;
  - confirm → écran login ;
  - forgot → écran reset ;
  - reset → écran login ;
  - login → `newMenu(c)` (tâche 12 ; d’ici là, un écran « Connecté en tant que … »).
  En cas d'erreur, le formulaire est rouvert et le message affiché. `esc` → retour à l'accueil.
- `cmd/client/main.go` : `tea.NewProgram(customer.New(client.New(env("BOUTIQUE_API", "http://localhost:8080")))).Run()`.

**Appels à l'API depuis un écran, sans génériques** : c'est le schéma Bubble Tea classique, à base de structs et d'un `switch` sur le type (module 6 du cours). Chaque écran déclare ses propres messages de résultat, par exemple :

```go
type loginDoneMsg struct { user shop.User; err error }
func (s authScreen) login() tea.Cmd {                    // une closure qui s'exécute en arrière-plan
	return func() tea.Msg { u, err := s.c.Login(s.email, s.password); return loginDoneMsg{u, err} }
}
// dans Update : switch msg := msg.(type) { case loginDoneMsg: if msg.err != nil { … } … }
```
Une interface Bubble Tea, c'est un `tea.Model`, c'est-à-dire une interface à 3 méthodes (`Init`, `Update`, `View`). Chaque écran est un struct qui la satisfait implicitement, et `App` ne connaît que cette interface.

Avant de coder, vérifier les API v2 avec `go doc charm.land/bubbletea/v2`, `go doc charm.land/huh/v2.Form` et `go doc charm.land/bubbles/v2/table` (en v2, `View()` renvoie `tea.View` et `tea.NewView(s)` le construit ; les touches arrivent en `tea.KeyPressMsg`).

- [ ] **Étape 1 : ajouter les dépendances** — `go get charm.land/bubbletea/v2@latest charm.land/bubbles/v2@latest charm.land/huh/v2@latest charm.land/lipgloss/v2@latest`
- [ ] **Étape 2 : implémenter `internal/tui`, puis `customer`, puis `cmd/client`**
- [ ] **Étape 3 : vérifier la compilation** — `go vet ./... && go build ./...` → aucune sortie
- [ ] **Étape 4 : vérification manuelle** (`BOUTIQUE_SMTP` vide, donc les codes s'affichent dans les logs du serveur) : `go run ./cmd/server` dans un terminal et `go run ./cmd/client` dans un autre. Scénario : s'inscrire → lire le code dans les logs → confirmer → se connecter → « Connecté en tant que … » ; un mauvais mot de passe affiche l'erreur en rouge ; mot de passe oublié → nouveau mot de passe → connexion.
- [ ] **Étape 5 : commit** — `feat(tui): app shell and customer auth screens`

---

### Tâche 11 : interface admin

**Fichiers :** créer `internal/tui/admin/admin.go`, `login.go`, `menu.go`, `orders.go`, `users.go`, `products.go` ; créer `cmd/admin/main.go`

**Interfaces :**
- Utilise : le socle `tui` et les méthodes admin du client
- Produit : `func New(c *client.Client) tea.Model` renvoie `tui.NewApp(newLogin(c))`

Comportement : la spec, section 5, ligne « Admin ». Précisions :
- Connexion : si le compte n'est pas admin (`u.Role != shop.RoleAdmin`), on appelle `Logout` et on affiche « accès réservé aux administrateurs ».
- Commandes :
  - Tableau : Réf, Client, Date, Total, Statut, Raison. `f` fait défiler le filtre de statut (tous → en attente → … → annulé).
  - `s` ouvre un `huh.Select` qui ne propose que les statuts permis par `shop.CanTransition` depuis le statut courant, plus un champ raison si « annulé » est choisi. Aucune transition possible → « aucun changement possible ».
  - `n` : sélection du client (`huh.Select` alimenté par `Users()`), puis ajout de lignes en boucle (sélection du produit via `SearchProducts({})`, quantité, « ajouter un autre produit ? »), puis `AdminCreateOrder`.
- Utilisateurs : tableau ID, Email, Rôle, Confirmé. Touches :
  - `n` : formulaire email, mot de passe, rôle ;
  - `e` : le même formulaire pré-rempli, mot de passe vide = inchangé ;
  - `c` : confirmer le compte ;
  - `suppr` : `huh.NewConfirm`, puis suppression.
- Produits : tableau du catalogue ; `n` ouvre un formulaire nom, description, catégorie, prix HT en euros (`ParseEuros`) et affiche la référence `PDT-…` créée.
- `cmd/admin/main.go` : comme `cmd/client`, avec `admin.New`.

- [ ] **Étape 1 : implémenter**
- [ ] **Étape 2 : vérifier la compilation** — `go vet ./... && go build ./...`
- [ ] **Étape 3 : vérification manuelle** :
  - se connecter avec un compte client → refusé ;
  - avec l'admin : ajouter un produit (la référence `PDT-` s'affiche) ;
  - créer une commande pour un client → elle apparaît « en attente » dans le tableau (le client la paiera à la tâche 12) ;
  - la passer à payé → en cours de livraison → livré ; annuler une autre commande sans raison → bloqué, avec une raison → la raison s’ffiche dans le tableau ;
  - créer, modifier et confirmer un utilisateur ; supprimer un client qui a des commandes → il disparaît, ses commandes restent visibles avec son email.
- [ ] **Étape 4 : commit** — `feat(tui): admin application`

---

### Tâche 12 : interface client — recherche, panier, paiement, commandes

**Fichiers :** créer `internal/tui/customer/menu.go`, `search.go`, `cart.go`, `card.go`, `orders.go`

**Interfaces :**
- Utilise : `tui.App`, `tui.Page`, `tui.NewTable`, les méthodes du client, `shop.FormatEuros`, `shop.ParseEuros` et `OrderStatus.Label`
- Produit :

```go
func newMenu(c *client.Client, u shop.User) tea.Model   // Rechercher / Mon panier / Mes commandes / Se déconnecter
func newCardScreen(c *client.Client, pay func(shop.Card) (shop.Order, error), back tea.Model) tea.Model
	// formulaire huh (numéro, MM/AA, CVC en mode masqué) ; succès → « Commande CMD-… payée » puis retour au menu avec Entrée
```
Comportement : la spec, section 5, ligne « Client ». Précisions :
- La recherche a 7 champs facultatifs. Les prix sont saisis en euros puis convertis avec `ParseEuros` ; une erreur bloque le formulaire grâce à `Validate` de huh.
- Tableau des résultats : Réf, Nom, Catégorie, Prix HT, Prix TTC. `Entrée` demande une quantité (`huh.NewInput`, entier > 0), appelle `AddToCart` et affiche « Ajouté au panier ».
- Panier : chaque touche (`+`, `-`, `suppr`) appelle `SetCartQuantity` puis réaffiche le panier renvoyé ; `p` ouvre `newCardScreen(c, c.Checkout, …)`, et un panier vide affiche « Votre panier est vide ».
- Commandes : `p` sur une commande en attente ouvre `newCardScreen(c, func(card) { return c.PayOrder(ref, card) }, …)`.
- `esc` → retour au menu sur chaque écran. Se déconnecter → `c.Logout()`, puis l'accueil.

- [ ] **Étape 1 : implémenter** (remplacer l’écran provisoire « Connecté en tant que … » de la tâche 10 par `newMenu`)
- [ ] **Étape 2 : vérifier la compilation** — `go vet ./... && go build ./...`
- [ ] **Étape 3 : vérification manuelle** : créer 3 produits avec l’interface admin (tâche 11). Côté client : rechercher par catégorie, puis par prix TTC → ajouter 2 produits → modifier une quantité → payer avec une carte expirée (erreur affichée) → payer avec `4242 4242 4242 4242` → la référence `CMD-…` s'affiche → « Mes commandes » montre « payé » → le panier est vide. Enfin, payer depuis « Mes commandes » la commande « en attente » créée par l’dmin à la tâche 11, et vérifier que la raison d’Ne commande annulée s’ffiche.
- [ ] **Étape 4 : commit** — `feat(tui): customer search, cart, payment, orders`

---

### Tâche 13 : accès SSH, README et Mailpit facultatif

**Fichiers :**
- Créer : `cmd/server/ssh.go` ; modifier `cmd/server/main.go`
- Créer : `README.md`, `compose.yaml` (un seul service `mailpit`, image `axllent/mailpit`, ports 1025 et 8025)

**Interfaces :**

```go
// ssh.go
func newSSHServer(addr string, newModel func() tea.Model) (*ssh.Server, error)
	// wish.NewServer(
	//   wish.WithAddress(addr),
	//   wish.WithHostKeyPath(".ssh/boutique_ed25519"),                 // générée au premier lancement
	//   wish.WithPublicKeyAuth(func(ssh.Context, ssh.PublicKey) bool { return true }),
	//   wish.WithKeyboardInteractiveAuth(func(ssh.Context, gossh.KeyboardInteractiveChallenge) bool { return true }),
	//   wish.WithMiddleware(bubbletea.Middleware(handler), activeterm.Middleware(), logging.Middleware()))
	// handler : func(ssh.Session) (tea.Model, []tea.ProgramOption) { return newModel(), nil }
```
- Dans `main.go`, deux serveurs SSH sont lancés : `:2222` avec `customer.New(client.New(apiURL))` et `:2223` avec `admin.New(client.New(apiURL))`, où `apiURL = "http://localhost" + port de BOUTIQUE_ADDR`. Chaque session SSH reçoit un client neuf, donc sa propre session de connexion.
- Lancement : les deux serveurs SSH partent dans une goroutine chacun (`go func() { log.Fatal(sshSrv.ListenAndServe()) }()`), puis l’API bloque le `main` avec `log.Fatal(httpSrv.ListenAndServe())`. Pas d’rrêt « propre » : `ctrl+c` coupe tout, et SQLite reste cohérent grâce aux transactions.
- `README.md` contient :
  - les prérequis (Go 1.27) ;
  - le lancement (`go run ./cmd/server`, puis `create-admin`) ;
  - les clients (`go run ./cmd/client`, `go run ./cmd/admin`, `ssh -p 2222 localhost`, `ssh -p 2223 localhost`) ;
  - les emails (par défaut dans les logs du serveur ; en option `docker compose up -d` puis `BOUTIQUE_SMTP=localhost:1025`, et la boîte de réception sur http://localhost:8025) ;
  - une carte de test (`4242 4242 4242 4242`) ;
  - le schéma d'architecture de la spec ;
  - un tableau « un paquet → un rôle ».

- [ ] **Étape 1 : ajouter la dépendance** — `go get charm.land/wish/v2@latest` ; vérifier les noms avec `go doc charm.land/wish/v2` et `go doc charm.land/wish/v2/bubbletea`
- [ ] **Étape 2 : implémenter `ssh.go` et le brancher dans `main.go`**
- [ ] **Étape 3 : vérifier**
  - `go vet ./... && go test ./...` → tout `ok`
  - `go run ./cmd/server` → logs « API :8080 », « SSH client :2222 », « SSH admin :2223 »
  - `ssh -p 2222 -o StrictHostKeyChecking=no localhost` → l'accueil client ; se connecter, ajouter au panier, payer
  - `ssh -p 2223 -o StrictHostKeyChecking=no localhost` → la connexion admin ; la commande payée en SSH apparaît
  - deux sessions SSH en parallèle restent indépendantes
  - si Docker tourne : `docker compose up -d`, puis `BOUTIQUE_SMTP=localhost:1025 go run ./cmd/server` ; une inscription → le code apparaît dans Mailpit (http://localhost:8025)
- [ ] **Étape 4 : commit** — `feat: ssh access via wish, readme, optional mailpit`

---

## Couverture de la spec

| Exigence de l'énoncé | Tâches |
|---|---|
| Inscription, connexion, confirmation par code, réinitialisation sans être connecté | 1, 2, 6, 10 |
| Recherche par nom, prix, description, catégorie, prix TTC | 3, 7, 12 |
| Panier lié au compte, quantités, total TTC, livraison gratuite, `BSK-` | 4, 7, 12 |
| Paiement par carte (numéro, expiration, CVC), sans Stripe | 1, 5, 7, 12 |
| Commandes : statuts, raison d'annulation, date, `CMD-` | 5, 7, 12 |
| Admin : gestion des commandes et des statuts, création pour un client | 5, 8, 11 |
| Admin : utilisateurs (créer, modifier, supprimer, confirmer) | 2, 8, 11 |
| Admin : ajout de produit, `PDT-` | 3, 8, 11 |
| Deux applications en ligne de commande séparées, Charm | 10–12 |
| `net/http` sans framework | 6–9 |
| `database/sql` + SQLite | 2–5 |
| Accès SSH client et admin | 13 |
