package store

// schema crée toutes les tables si elles n'existent pas encore.
// Il est exécuté à chaque démarrage : sur une base existante, il ne change rien.
const schema = `
CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY,
	email         TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role          TEXT NOT NULL CHECK (role IN ('customer', 'admin')),
	confirmed     INTEGER NOT NULL DEFAULT 0,
	created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Codes de confirmation d'inscription et de réinitialisation du mot de passe :
-- un seul code actif par utilisateur et par usage.
CREATE TABLE IF NOT EXISTS codes (
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	purpose    TEXT NOT NULL,
	code       TEXT NOT NULL,
	expires_at TIMESTAMP NOT NULL,
	attempts   INTEGER NOT NULL DEFAULT 0, -- mauvais essais (le code est détruit au 5e)
	PRIMARY KEY (user_id, purpose)
);

CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS products (
	id          INTEGER PRIMARY KEY,
	ref         TEXT NOT NULL UNIQUE,
	name        TEXT NOT NULL,
	description TEXT NOT NULL,
	category    TEXT NOT NULL,
	price_ht    INTEGER NOT NULL CHECK (price_ht >= 0),
	price_ttc   INTEGER NOT NULL,
	created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Un panier au plus par utilisateur (UNIQUE), supprimé au paiement.
CREATE TABLE IF NOT EXISTS carts (
	id      INTEGER PRIMARY KEY,
	ref     TEXT NOT NULL UNIQUE,
	user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS cart_items (
	cart_id    INTEGER NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
	product_id INTEGER NOT NULL REFERENCES products(id),
	quantity   INTEGER NOT NULL CHECK (quantity > 0),
	PRIMARY KEY (cart_id, product_id)
);

-- Une commande garde une copie de l'email du client : si le compte est supprimé,
-- user_id passe à NULL mais la commande reste lisible.
CREATE TABLE IF NOT EXISTS orders (
	id            INTEGER PRIMARY KEY,
	ref           TEXT NOT NULL UNIQUE,
	user_id       INTEGER REFERENCES users(id) ON DELETE SET NULL,
	user_email    TEXT NOT NULL,
	cart_ref      TEXT NOT NULL DEFAULT '',
	status        TEXT NOT NULL CHECK (status IN ('pending', 'paid', 'shipping', 'delivered', 'cancelled')),
	cancel_reason TEXT NOT NULL DEFAULT '',
	card_last4    TEXT NOT NULL DEFAULT '',
	created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Les lignes de commande copient le produit (nom, prix) au moment de la commande.
CREATE TABLE IF NOT EXISTS order_items (
	order_id       INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
	product_ref    TEXT NOT NULL,
	name           TEXT NOT NULL,
	unit_price_ttc INTEGER NOT NULL,
	quantity       INTEGER NOT NULL CHECK (quantity > 0),
	PRIMARY KEY (order_id, product_ref)
);
`
