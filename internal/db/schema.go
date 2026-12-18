package db

const schema = `
CREATE TABLE IF NOT EXISTS users (
    id            BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL DEFAULT 'client' CHECK (role IN ('client', 'admin')),
    confirmed     BOOLEAN     NOT NULL DEFAULT FALSE,
    confirm_code  TEXT,
    reset_code    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sessions (
    token      TEXT        PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS products (
    id          BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ref         TEXT        NOT NULL UNIQUE,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    category    TEXT        NOT NULL,
    price_ht    BIGINT      NOT NULL CHECK (price_ht >= 0),
    vat_rate    BIGINT      NOT NULL DEFAULT 20 CHECK (vat_rate >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);

CREATE TABLE IF NOT EXISTS baskets (
    id         BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ref        TEXT        NOT NULL UNIQUE,
    user_id    BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status     TEXT        NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'paid')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_one_open_basket
    ON baskets(user_id) WHERE status = 'open';

CREATE TABLE IF NOT EXISTS basket_items (
    basket_id  BIGINT NOT NULL REFERENCES baskets(id)  ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    quantity   BIGINT NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (basket_id, product_id)
);

CREATE TABLE IF NOT EXISTS orders (
    id            BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ref           TEXT        NOT NULL UNIQUE,
    user_id       BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    basket_id     BIGINT      REFERENCES baskets(id) ON DELETE SET NULL,
    status        TEXT        NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'paid', 'shipping', 'delivered', 'cancelled')),
    cancel_reason TEXT,
    card_last4    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status <> 'cancelled' OR cancel_reason IS NOT NULL)
);

-- identifiant du paiement chez Stripe (pi_...) ; ALTER pour les bases déjà créées
ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_id TEXT;
-- date du remboursement Stripe (annulation d'une commande payée) ; NULL = pas remboursée
ALTER TABLE orders ADD COLUMN IF NOT EXISTS refunded_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id);

CREATE TABLE IF NOT EXISTS order_items (
    order_id       BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id     BIGINT NOT NULL REFERENCES products(id),
    quantity       BIGINT NOT NULL CHECK (quantity > 0),
    unit_price_ttc BIGINT NOT NULL CHECK (unit_price_ttc >= 0),
    PRIMARY KEY (order_id, product_id)
);
`
