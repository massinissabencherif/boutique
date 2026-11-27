# Boutique — e-commerce en ligne de commande, en Go

Une plateforme d'achat utilisable entièrement dans le terminal : une **API HTTP** (`net/http`),
une **interface client** et une **interface d'administration** (Charm : Bubble Tea, Bubbles, Huh, Lip Gloss),
toutes deux accessibles aussi **en SSH** (Wish). Les données sont dans **SQLite** via `database/sql`.

L'énoncé du défi est dans [prompt.md](prompt.md) ; les décisions prises pour le compléter sont dans
[la spécification](docs/specs/2026-11-27-boutique-cli-design.md).

## Démarrer

Prérequis : Go 1.27. Aucune base de données à installer : SQLite est un fichier (`boutique.db`), et son driver est écrit en Go.

```bash
# 1. Créer le premier administrateur
go run ./cmd/server create-admin admin@boutique.fr admin1234

# 2. Lancer le serveur : API sur :8080, SSH client sur :2222, SSH admin sur :2223
go run ./cmd/server

# 3. Dans d'autres terminaux
go run ./cmd/client     # interface client
go run ./cmd/admin      # interface d'administration
ssh -p 2222 localhost   # interface client, en SSH
ssh -p 2223 localhost   # interface d'administration, en SSH
```

En SSH, n'importe quelle clé, ou n'importe quel mot de passe SSH, est accepté : l'identification
(email et mot de passe) se fait ensuite dans l'interface, comme en local.

### Les emails

Les codes de confirmation et de réinitialisation sont envoyés par email.

- **Par défaut**, ils s'affichent dans les logs du serveur (`[mail] à bob@x.fr — Votre code Boutique …`).
- **Avec Docker**, on peut les recevoir dans une vraie boîte mail locale (Mailpit) :
  ```bash
  docker compose up -d
  BOUTIQUE_SMTP=localhost:1025 go run ./cmd/server
  ```
  puis ouvrir http://localhost:8025.

### Configuration

| Variable | Défaut | Rôle |
|---|---|---|
| `BOUTIQUE_ADDR` | `:8080` | adresse de l'API |
| `BOUTIQUE_DB` | `boutique.db` | fichier SQLite |
| `BOUTIQUE_SMTP` | *(vide)* | serveur SMTP `hôte:port` ; vide = emails dans les logs |
| `BOUTIQUE_SSH_CLIENT` | `:2222` | SSH de l'interface client |
| `BOUTIQUE_SSH_ADMIN` | `:2223` | SSH de l'interface d'administration |
| `BOUTIQUE_API` | `http://localhost:8080` | adresse de l'API, pour `cmd/client` et `cmd/admin` |

## Scénario de démonstration

1. **Admin** : se connecter, ajouter 2 ou 3 produits (*Produits → n*). Chacun reçoit une référence `PDT-XXXXXX`,
   et son prix TTC est calculé (TVA 20 %).
2. **Client** : *Créer un compte*, lire le code dans les logs (ou dans Mailpit), *Confirmer mon compte*, se connecter.
3. *Rechercher* par nom, description, catégorie, prix HT ou prix TTC (critères combinables), puis ajouter au panier (`entrée`).
4. *Mon panier* : `+` et `-` changent la quantité, `x` retire le produit ; le total TTC s'affiche (livraison offerte).
   Le panier a une référence `BSK-XXXXXX`.
5. `p` pour payer. Carte de test : `4242 4242 4242 4242`, une date future (`12/30`), un CVC (`123`).
   La commande `CMD-XXXXXX` est créée au statut « payé ».
6. **Admin** : *Commandes*, `s` pour la faire passer à « en cours de livraison » puis « livré ». Une annulation exige une raison,
   que le client voit dans *Mes commandes*.
7. **Admin** : `n` dans *Commandes* crée une commande pour un client. Elle est « en attente », et le client la paie depuis
   *Mes commandes* (`p`).
8. **Admin** : *Utilisateurs* pour créer, modifier, confirmer (`c`) ou supprimer (`x`) un compte. Les commandes d'un compte
   supprimé sont conservées.

Mot de passe oublié : depuis l'accueil client, sans être connecté ; un code est envoyé par email.

## Architecture

```
TUI client  ─┐                    ┌─ SSH :2222 (wish) → même TUI client
TUI admin   ─┼─ HTTP JSON ─► API ─┤
             │                    └─ SSH :2223 (wish) → même TUI admin
             └──────────────────── store (database/sql) ─► SQLite
```

Les interfaces ne touchent jamais à la base : tout passe par l'API, en local comme en SSH.

| Paquet | Rôle |
|---|---|
| `internal/shop` | Types du domaine et règles pures : TTC, validation (email, mot de passe, carte, Luhn), statuts, identifiants, hachage PBKDF2. |
| `internal/store` | Tout le SQL (`database/sql` + SQLite), avec des transactions pour les opérations en plusieurs écritures. |
| `internal/api` | Le serveur `net/http` : routes, authentification par jeton, JSON, et l'unique conversion erreur → code HTTP. |
| `internal/mail` | L'envoi des emails : SMTP (`net/smtp`) ou logs. |
| `internal/client` | Le client Go de l'API, utilisé par les deux interfaces. |
| `internal/tui` | Socle des interfaces : navigation entre écrans, écran formulaire, styles. |
| `internal/tui/customer`, `internal/tui/admin` | Les écrans client et administration. |
| `cmd/server`, `cmd/client`, `cmd/admin` | Les trois programmes. |

## API

JSON partout ; erreurs au format `{"error": "message"}`. Routes `/auth/*` publiques, le reste demande
`Authorization: Bearer <jeton>`, et `/admin/*` un compte administrateur. Liste complète : section 4 de la spécification.

## Tests

```bash
go test ./...          # tous les tests
go test -cover ./...   # avec la couverture
go vet ./...
```

Les tests n'utilisent que la bibliothèque standard (`testing`, `net/http/httptest`) : tests en table avec `t.Run`,
base SQLite temporaire pour chaque test, et l'API testée de bout en bout.
