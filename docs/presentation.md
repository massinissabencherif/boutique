# Présentation Boutique — trame (≈ 2 min 45)

L'ordre suit l'énoncé (`prompt.md`). Ce qui est **en gras** est à faire à l'écran ; le texte entre guillemets est à dire.

## Avant de commencer (hors chrono)

Il faut trois terminaux : **Serveur** (on y lit les codes reçus par email), **Client** et **Admin**. Compter 5 minutes de préparation.

1. Terminal **Serveur** : partir d'une base vide, créer l'administrateur, puis lancer le serveur.
   ```bash
   rm -f boutique.db
   go run ./cmd/server create-admin admin@boutique.fr admin1234
   go run ./cmd/server
   ```
2. Terminal **Admin** : `ssh -p 2223 localhost`, puis se connecter avec `admin@boutique.fr` / `admin1234`.
   - **Produits → `n`**, quatre fois :

     | Nom | Description | Catégorie | Prix HT |
     |---|---|---|---|
     | `Souris sans fil` | `Souris optique 2,4 GHz` | `Informatique` | `19,99` |
     | `Tapis de souris` | `Tapis antidérapant` | `Informatique` | `9,99` |
     | `Mug isotherme` | `Garde au chaud 6 h` | `Cuisine` | `8,25` |
     | `Casque Bluetooth` | `Réduction de bruit` | `Informatique` | `79,00` |

   - **Utilisateurs → `n`** : `lea.martin@demo.fr` / `demo1234` (un compte créé par l'admin est déjà confirmé).
   - **Commandes → `n`**, cinq fois : client `lea.martin@demo.fr`, produit *Mug isotherme*, quantité `1`. Puis, avec **`s`** :
     laisser la 1re « en attente » ; passer la 2e à « payé » ; la 3e à « payé » puis « en cours de livraison » ;
     la 4e jusqu'à « livré » ; annuler la 5e avec la raison `Rupture de stock`.
3. Terminal **Client** : `go run ./cmd/client`. **Créer un compte** `nina.roux@demo.fr` / `demo1234`, puis **`esc`** sans saisir le code : elle reste non confirmée.
4. Arrêter le serveur (`ctrl+c`), faire une copie de secours de la base (`cp boutique.db boutique.db.demo`), puis relancer `go run ./cmd/server`.
5. Relancer l'interface client (`go run ./cmd/client`) pour revenir à l'accueil.

| Compte | Mot de passe | Contenu |
|---|---|---|
| `admin@boutique.fr` | `admin1234` | administrateur |
| `lea.martin@demo.fr` | `demo1234` | une commande dans chaque statut (plan B) |
| `nina.roux@demo.fr` | `demo1234` | inscrite, **pas confirmée** |

Carte de test : `4242 4242 4242 4242`, `12/30`, `123`.

---

## 0:00 – 0:20 · Le projet

> « C'est une plateforme e-commerce entièrement en ligne de commande, écrite en Go.
> Il y a deux applications séparées, une pour les clients et une pour l'administration.
> Elles communiquent avec un serveur HTTP écrit avec `net/http`, sans framework.
> Les données sont dans SQLite, via `database/sql`.
> Les interfaces sont faites avec Charm : Bubble Tea, Bubbles, Huh et Lip Gloss.
> Et les deux applications sont aussi accessibles en SSH. »

## 0:20 – 0:30 · L'architecture

> « Il n'y a qu'un seul chemin vers les données : les interfaces, en local comme en SSH, passent toutes par l'API. Aucune ne touche directement à la base. »

## 0:30 – 1:25 · Côté client

**Authentification**
- **Créer un compte** : `demo@demo.fr` / `demo1234`.
  > « Un code de confirmation unique et aléatoire est envoyé par email. En développement, il s'affiche dans les logs : le voici. »
- L'écran de confirmation s'ouvre tout seul, avec l'email prérempli : **taper le code** lu dans le terminal Serveur. L'écran de connexion suit : **saisir le mot de passe**.
  > « Le mot de passe oublié fonctionne pareil, sans être connecté. »

**Recherche**
- **Rechercher** : Catégorie `informatique`, Prix TTC maximum `50`. On obtient la souris et le tapis de souris.
  > « On peut chercher par nom, description, catégorie, prix HT ou prix TTC, et combiner les critères. »
- **`entrée`** sur la souris, quantité `2`. Puis **`/`**, Nom `mug`, **`entrée`**, quantité `1`.

**Panier**
- **Mon panier** : appuyer sur **`+`** sur le mug, puis **`x`** pour le retirer.
  > « Le panier a sa référence BSK, il est enregistré en base et lié au compte. Le total est TTC, et la livraison est gratuite. »

**Paiement**
- **`p`** : saisir la carte de test.
  > « Pas de vrai prestataire de paiement : on contrôle le numéro avec l'algorithme de Luhn, la date et le CVC. On ne garde que les 4 derniers chiffres. »

**Commande**
- **Mes commandes**.
  > « La commande a sa référence CMD, sa date et son statut : payé. »

## 1:25 – 2:20 · Côté admin, en SSH

> « L'admin, je l'ai ouvert en SSH, avec `ssh -p 2223 localhost`. Ce sont les mêmes écrans, avec toutes les fonctionnalités. »

**Gestion des commandes**
- **Commandes** : la liste montre tous les statuts.
  > « En attente, payé, en cours de livraison, livré, et annulé avec sa raison. »
- Sur la commande de `demo@demo.fr`, **`s`**, puis « en cours de livraison ».
  > « Seules les transitions autorisées sont proposées. »
- **`n`** : client `demo@demo.fr`, produit *Casque Bluetooth*, quantité `1`.
  > « L'admin peut créer une commande pour n'importe quel client. Elle démarre en attente. »

**Gestion des utilisateurs**
- **Utilisateurs** : sur `nina.roux@demo.fr`, appuyer sur **`c`** pour la confirmer.
  > « On peut aussi créer (`n`), modifier (`e`) et supprimer (`x`) un compte. Les commandes d'un compte supprimé sont conservées. »

**Gestion des produits**
- **Produits**, **`n`** : `Webcam HD`, `1080p, micro intégré`, `Informatique`, `49,90`.
  > « La référence PDT est générée, et le prix TTC est calculé : 59,88 €. »

## 2:20 – 2:35 · Retour côté client

- Faire **`esc`** puis rouvrir **Mes commandes** : la première commande est passée « en cours de livraison ».
- Sur la nouvelle commande « en attente », appuyer sur **`p`** pour la payer.
  > « Le client retrouve ce que l'admin a fait : le statut a changé, et il peut payer la commande créée pour lui. »

## 2:35 – 2:50 · Pour finir

> « Le tout est couvert par près de 200 tests Go, avec seulement la bibliothèque standard : des tests en table, et l'API testée de bout en bout.
> Ils se lancent avec `go test ./...`. Merci ! »

---

## Si on me pose des questions

| Question | Réponse courte |
|---|---|
| Pourquoi SQLite ? | L'énoncé autorise PostgreSQL ou SQLite. SQLite tient dans un fichier, sans Docker, et le driver `modernc.org/sqlite` est écrit en Go. |
| Pourquoi passer par l'API même en SSH ? | Un seul chemin vers les données. Les mêmes contrôles s'appliquent partout, et les mêmes écrans servent en local et en SSH. |
| Les mots de passe ? | Hachés en PBKDF2-SHA256 (600 000 itérations, sel aléatoire). Jamais stockés en clair. |
| Le code de confirmation ? | 6 chiffres tirés avec `crypto/rand`, valable 15 min, à usage unique, détruit après 5 mauvais essais. |
| Les identifiants PDT/BSK/CMD ? | 6 caractères `0-9A-Z` tirés avec `crypto/rand`. Une contrainte `UNIQUE` en base, et un nouveau tirage en cas de collision. |
| Les droits ? | Jeton de session dans l'en-tête `Authorization`. Les routes `/admin/*` renvoient 403 à un client. |
| La carte ? | Contrôle de Luhn, date non dépassée, CVC à 3 chiffres. On ne garde que les 4 derniers chiffres. |

## Plan B

- L'inscription bloque : se connecter avec `lea.martin@demo.fr` / `demo1234`. Elle a déjà une commande dans chaque statut.
- Une interface se fige : `ctrl+c`, puis relancer `go run ./cmd/client` ou `ssh -p 2223 localhost`.
- La base est en désordre : arrêter le serveur (`ctrl+c`), `cp boutique.db.demo boutique.db`, relancer `go run ./cmd/server`, puis reconnecter les deux interfaces.
