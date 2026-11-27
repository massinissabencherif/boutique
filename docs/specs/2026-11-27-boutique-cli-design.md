# Boutique CLI — Spécification

Source : `prompt.md` (énoncé du défi). Ce document tranche tout ce que l'énoncé laisse ouvert.

**Principe directeur** : on traite le défi comme une commande client. On livre ce que l'énoncé demande,
on comble chaque trou par le choix cohérent le plus simple, et on n'ajoute aucune fonctionnalité bonus.
Le code doit pouvoir s'expliquer fichier par fichier.

## 1. Règles techniques

| Sujet | Décision |
|---|---|
| Framework | Charmbracelet uniquement (`charm.land/bubbletea/v2`, `bubbles/v2`, `huh/v2`, `lipgloss/v2`, `wish/v2`). Tout le reste vient de la bibliothèque standard. |
| Exceptions | Le driver SQLite `modernc.org/sqlite` (pur Go, sans cgo), parce que `database/sql` ne fonctionne pas sans driver. Les dépendances que Charm amène lui-même sont acceptées. |
| Go | 1.27 (`net/http` avec routes `"POST /chemin/{param}"`, `crypto/pbkdf2`). |
| Base | SQLite, un seul fichier (`boutique.db`), via un driver écrit en Go pur : pas de serveur de base, pas de Docker. Le schéma est une constante Go appliquée au démarrage (`CREATE TABLE IF NOT EXISTS`). Pas d'outil de migration. |
| Référence | `prompt.md` fait foi. En cas de doute, on suit sa lettre. |
| 100 % Go | Tout le code est en Go. Pas de Makefile, de script shell ni de fichier `.sql` : le SQL vit en chaînes dans le code Go (imposé par `database/sql`). Docker (cité dans `prompt.md`) ne sert qu'à un Mailpit **facultatif** pour voir les emails dans un navigateur ; sans lui, les emails s'affichent dans les logs. |
| Style | Le code reste dans le périmètre de `docs/Cours.pdf` (modules 1 à 10) : pas de génériques ni de `context`, des erreurs sentinelles et un type `ValidationError`, les interfaces déclarées côté consommateur, des tests en table avec `t.Run`. |
| Tests | Uniquement le package `testing` standard (avec `net/http/httptest`). |
| Langue | Interface et messages d'erreur en français, code en anglais. |
| Argent | Toujours en centimes (`int64`). L'affichage passe par `FormatEuros` : `1250` → `12,50 €`. |

## 2. Architecture

Trois programmes dans un seul module Go (`boutique`) :

- **`cmd/server`** : l'API HTTP (`:8080`) et les deux serveurs SSH (`:2222` client, `:2223` admin).
  Sous-commande `server create-admin <email> <mot-de-passe>` pour créer le premier admin.
- **`cmd/client`** : l'interface client dans le terminal.
- **`cmd/admin`** : l'interface admin dans le terminal.

Les interfaces (en local comme en SSH) ne parlent **qu'à l'API HTTP**. En SSH, l'interface tourne dans le
processus serveur et appelle `http://localhost:8080` comme le ferait un terminal local. Il n'y a donc qu'un
seul chemin vers les données, et les mêmes écrans servent en local et en SSH.

```
TUI client  ─┐                    ┌─ SSH :2222 (wish) → même TUI client
TUI admin   ─┼─ HTTP JSON ─► API ─┤
             │                    └─ SSH :2223 (wish) → même TUI admin
             └──────────────────── store (database/sql) ─► SQLite
```

Paquets :

| Paquet | Rôle |
|---|---|
| `internal/shop` | Types du domaine, types JSON partagés et règles pures (TTC, carte, statuts, identifiants, mots de passe). Aucun accès réseau ni base. |
| `internal/store` | Tout le SQL. Une fonction par opération, avec une transaction quand plusieurs écritures doivent réussir ensemble. |
| `internal/mail` | L'envoi d'emails : SMTP (`net/smtp`), ou affichage dans les logs si aucun serveur SMTP n'est configuré. |
| `internal/api` | Le serveur `net/http` : routes, authentification, JSON, conversion des erreurs en codes HTTP. |
| `internal/client` | Le client Go de l'API, utilisé par les deux interfaces. |
| `internal/tui` | Le socle commun des interfaces : styles, navigation, appels asynchrones. |
| `internal/tui/customer`, `internal/tui/admin` | Les écrans des deux applications. |

Configuration par variables d'environnement : `BOUTIQUE_ADDR` (`:8080`), `BOUTIQUE_DB` (`boutique.db`),
`BOUTIQUE_SMTP` (vide = emails dans les logs du serveur ; `hôte:port` = envoi via ce serveur SMTP), `BOUTIQUE_API` (`http://localhost:8080`).

## 3. Décisions fonctionnelles

### Authentification
- L'email est nettoyé (`TrimSpace`) puis mis en minuscules partout. Le mot de passe fait 8 caractères minimum.
- Les mots de passe sont hachés en PBKDF2-SHA256 (600 000 itérations, sel aléatoire de 16 octets),
  stockés au format `pbkdf2$600000$<sel hex>$<hash hex>`.
- **Inscription** : création d'un compte non confirmé, puis envoi par email d'un code à 6 chiffres valable 15 minutes.
- **Confirmation** : email + code. Le code ne sert qu'une fois. Après 5 mauvais essais, le code est détruit (protection contre la force brute) : il faut en redemander un. On peut demander un nouveau code (« renvoyer le code »).
- **Connexion** : refusée tant que le compte n'est pas confirmé (message « compte non confirmé »).
  Une connexion réussie renvoie un jeton de session aléatoire (32 octets en hex), valable 24 h,
  envoyé ensuite dans l'en-tête `Authorization: Bearer <jeton>`.
- **Mot de passe oublié** : on saisit son email et on reçoit un code (même mécanique que la confirmation).
  On saisit ensuite email + code + nouveau mot de passe, ce qui ferme toutes les sessions ouvertes.
  La réponse est identique que l'email existe ou non, pour ne pas révéler quels comptes existent.
- **Rôles** : `customer` ou `admin`, dans la même table. L'interface admin refuse un compte qui n'est pas admin.
  L'API refuse les routes `/admin/*` aux non-admins (403).
- Toutes les routes sauf `/auth/*` demandent d'être connecté.

### Produits
- Champs : référence `PDT-XXXXXX`, nom, description, catégorie (texte libre), prix HT, prix TTC.
- **TVA unique à 20 %**. Le prix TTC est calculé une seule fois, à la création (`(HT×120+50)/100`), puis stocké.
  Comme un produit ne peut pas être modifié, les deux prix restent toujours cohérents.
- **L'admin peut seulement ajouter un produit**, comme le dit l'énoncé : pas de modification, pas de suppression, pas de stock.
- **Recherche** : filtres facultatifs, combinés (tous doivent être vérifiés) :
  le nom contient, la description contient, catégorie exacte (les trois sans tenir compte des majuscules),
  prix HT min/max, prix TTC min/max. Sans aucun filtre, la recherche liste tout le catalogue.

### Panier
- Un panier au plus par utilisateur, avec une référence `BSK-XXXXXX`. Il est créé au premier ajout,
  et chaque modification est enregistrée aussitôt en base : c'est le « panier sauvegardé » de l'énoncé.
- Quantité saisie : entre 1 et 999. Prix d'un produit : entre 0 et 1 000 000 € HT.
- Actions possibles : ajouter un produit (la quantité s'additionne), fixer une quantité (0 = retirer le produit),
  afficher le total TTC. La livraison est toujours gratuite.
- Au paiement, le panier est supprimé. Le prochain ajout crée un nouveau panier avec une nouvelle référence.

### Paiement
- Saisie : numéro de carte, date d'expiration `MM/AA`, CVC.
- Vérifications : de 13 à 19 chiffres (espaces ignorés) avec contrôle de Luhn, carte non expirée
  (valable jusqu'à la fin du mois indiqué), CVC de 3 chiffres. Pas de prestataire de paiement réel et pas de refus simulé.
- On ne stocke que les **4 derniers chiffres** de la carte, jamais le numéro complet ni le CVC.

### Commandes
- Référence `CMD-XXXXXX`, date de création, articles (copie de la référence, du nom, du prix TTC unitaire
  et de la quantité au moment de la commande), total TTC, statut, raison d'annulation.
- Statuts : `pending` (en attente), `paid` (payé), `shipping` (en cours de livraison), `delivered` (livré), `cancelled` (annulé).
- Une commande naît de deux façons :
  1. **Le client paie son panier** : la commande est créée directement « payé » et le panier est supprimé,
     le tout dans une seule transaction.
  2. **L'admin crée une commande** pour un client (utilisateur + produits avec quantités) : elle démarre
     « en attente », et le client la paie depuis « Mes commandes ».
  « En attente » veut donc toujours dire « créée mais pas encore payée ».
- Changements de statut autorisés (une seule table de règles, utilisée par toute l'application) :

  | Depuis | Vers |
  |---|---|
  | en attente | payé, annulé |
  | payé | en cours de livraison, annulé |
  | en cours de livraison | livré |
  | livré, annulé | aucun |

- Seul l'admin change les statuts à la main. Une annulation exige une raison.
- Le client **consulte** ses commandes (statut, et raison si elle est annulée) et paie celles « en attente ».
  Il ne peut pas annuler, puisque l'énoncé ne le prévoit pas.

### Gestion des utilisateurs (admin)
- Lister, créer (email, mot de passe, rôle ; compte confirmé d'office), modifier (email, rôle, et mot de passe
  si on en saisit un), confirmer un compte, supprimer.
- **La suppression est toujours possible** (`prompt.md` ne pose aucune condition). Sa session, son panier et ses codes
  partent avec lui. Ses commandes restent pour l'historique : chaque commande garde une copie de l'email du client,
  et son lien vers le compte supprimé est vidé (`ON DELETE SET NULL`).

### Identifiants métier
- Format `PRÉFIXE-` suivi de 6 caractères parmi `0-9A-Z`, tirés avec `crypto/rand`. Une contrainte `UNIQUE`
  en base garantit l'unicité, et on retire un nouvel identifiant (jusqu'à 5 fois) en cas de collision.

### Hors périmètre (volontairement)
Pas de stock, pas de modification ni suppression de produit, pas d'annulation par le client, pas de pagination
(les listes défilent dans l'interface), pas de remboursement.

## 4. API HTTP

JSON partout. Les erreurs ont la forme `{"error": "<message en français>"}`.

| Méthode et route | Accès | Rôle |
|---|---|---|
| `POST /auth/register` | public | `{email, password}` → 201 |
| `POST /auth/confirm` | public | `{email, code}` → 204 |
| `POST /auth/resend-confirmation` | public | `{email}` → 204 |
| `POST /auth/login` | public | `{email, password}` → `{token, user}` |
| `POST /auth/forgot-password` | public | `{email}` → 204 (toujours) |
| `POST /auth/reset-password` | public | `{email, code, password}` → 204 |
| `POST /auth/logout` | connecté | 204 |
| `GET /me` | connecté | `User` |
| `GET /products?name=&description=&category=&min_ht=&max_ht=&min_ttc=&max_ttc=` | connecté | `[]Product` (prix en centimes) |
| `GET /cart` | connecté | `Cart` |
| `POST /cart/items` | connecté | `{product_ref, quantity}`, ajoute → `Cart` |
| `PUT /cart/items/{ref}` | connecté | `{quantity}`, fixe (0 = retire) → `Cart` |
| `POST /cart/checkout` | connecté | `Card` → 201 `Order` |
| `GET /orders` | connecté | `[]Order` (les siennes) |
| `POST /orders/{ref}/pay` | connecté | `Card` → `Order` |
| `GET /admin/orders?status=` | admin | `[]Order` |
| `POST /admin/orders` | admin | `{user_id, items:[{product_ref, quantity}]}` → 201 `Order` |
| `PUT /admin/orders/{ref}/status` | admin | `{status, reason}` → `Order` |
| `GET /admin/users` | admin | `[]User` |
| `POST /admin/users` | admin | `{email, password, role}` → 201 `User` |
| `PUT /admin/users/{id}` | admin | `{email, role, password?}` → `User` |
| `POST /admin/users/{id}/confirm` | admin | 204 |
| `DELETE /admin/users/{id}` | admin | 204 |
| `POST /admin/products` | admin | `{name, description, category, price_ht}` → 201 `Product` |

Codes HTTP : 400 donnée invalide, 401 non connecté ou mauvais identifiants, 403 interdit ou compte non confirmé,
404 introuvable (y compris la commande d'un autre utilisateur), 409 conflit (email déjà pris,
changement de statut interdit, panier vide).

## 5. Interfaces (TUI)

- **Client** : un écran d'accueil (Se connecter / S'inscrire / Confirmer mon compte / Mot de passe oublié),
  puis un menu (Rechercher, Mon panier, Mes commandes, Se déconnecter).
  - Recherche : formulaire `huh`, puis un tableau de résultats. `Entrée` sur une ligne demande la quantité et ajoute au panier.
  - Panier : un tableau, `+` et `-` changent la quantité, `suppr` retire le produit, `p` ouvre le formulaire de carte.
    Après paiement, on affiche la référence `CMD-…`.
  - Commandes : un tableau (référence, date, total, statut, raison) ; `p` paie une commande en attente.
- **Admin** : la connexion (refusée si le compte n'est pas admin), puis un menu Commandes / Utilisateurs / Produits.
  - Commandes : tableau filtrable par statut, `s` change le statut (avec la raison si on annule), `n` crée une commande.
  - Utilisateurs : tableau, `n` crée, `e` modifie, `c` confirme, `suppr` supprime (après confirmation).
  - Produits : le catalogue, `n` ajoute un produit.
- **SSH** : `ssh -p 2222 localhost` ouvre l'interface client et `ssh -p 2223 localhost` l'interface admin.
  N'importe qui peut se connecter en SSH : l'authentification se fait dans l'interface, avec email et mot de passe.
  La clé d'hôte est générée au premier lancement dans `.ssh/`.

## 6. Livrables
README (installation, lancement, scénario de démo), `compose.yaml` avec Mailpit (facultatif),
tests sur `shop`, `store`, `api` et `client`.
