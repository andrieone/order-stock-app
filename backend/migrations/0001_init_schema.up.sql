-- Users who can place orders (no auth: selected from a dropdown in the UI).
CREATE TABLE users (
    id         BIGSERIAL   PRIMARY KEY,
    name       TEXT        NOT NULL,
    email      TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Money is stored as BIGINT in the smallest currency unit (IDR) to avoid
-- floating point rounding. CHECK (stock >= 0) is the last line of defense:
-- even a logic bug can never persist negative stock.
CREATE TABLE products (
    id         BIGSERIAL   PRIMARY KEY,
    sku        TEXT        NOT NULL UNIQUE,
    name       TEXT        NOT NULL,
    price      BIGINT      NOT NULL CHECK (price >= 0),
    stock      INTEGER     NOT NULL CHECK (stock >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id           BIGSERIAL   PRIMARY KEY,
    user_id      BIGINT      NOT NULL REFERENCES users (id),
    status       TEXT        NOT NULL CHECK (status IN ('COMPLETED', 'CANCELLED')),
    total_items  INTEGER     NOT NULL CHECK (total_items > 0),
    total_amount BIGINT      NOT NULL CHECK (total_amount >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    cancelled_at TIMESTAMPTZ,
    -- cancelled_at is set if and only if the order is cancelled
    CONSTRAINT orders_cancelled_at_matches_status
        CHECK ((status = 'CANCELLED') = (cancelled_at IS NOT NULL))
);

CREATE INDEX idx_orders_user_id    ON orders (user_id);
CREATE INDEX idx_orders_created_at ON orders (created_at DESC);

-- product_name and unit_price are snapshots taken when the order is placed,
-- so later product edits never change order history.
CREATE TABLE order_items (
    id           BIGSERIAL PRIMARY KEY,
    order_id     BIGINT    NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    product_id   BIGINT    NOT NULL REFERENCES products (id),
    product_name TEXT      NOT NULL,
    unit_price   BIGINT    NOT NULL CHECK (unit_price >= 0),
    quantity     INTEGER   NOT NULL CHECK (quantity > 0),
    subtotal     BIGINT    NOT NULL CHECK (subtotal >= 0),
    CONSTRAINT order_items_unique_product UNIQUE (order_id, product_id)
);

CREATE INDEX idx_order_items_product_id ON order_items (product_id);
