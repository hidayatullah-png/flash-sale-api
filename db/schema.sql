-- Skema database Flash Sale API.
-- Urutan tabel mengikuti relasi foreign key: users -> products -> flash_sale_slots -> orders.

CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    username   VARCHAR(50)  NOT NULL UNIQUE,
    email      VARCHAR(100) NOT NULL UNIQUE,
    password   VARCHAR(255) NOT NULL,
    role       VARCHAR(20)  NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    is_active  BOOLEAN      NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS products (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255)   NOT NULL,
    description TEXT           NOT NULL DEFAULT '',
    price       NUMERIC(14, 2) NOT NULL CHECK (price >= 0),
    stock       INTEGER        NOT NULL DEFAULT 0 CHECK (stock >= 0),
    version     INTEGER        NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

-- Jadwal sesi flash sale per produk (dipakai checkout Sukma dan endpoint /flash-sales).
CREATE TABLE IF NOT EXISTS flash_sale_slots (
    id          SERIAL PRIMARY KEY,
    product_id  INTEGER        NOT NULL REFERENCES products(id),
    flash_price NUMERIC(14, 2) NOT NULL CHECK (flash_price >= 0),
    quota       INTEGER        NOT NULL CHECK (quota >= 0),
    start_time  TIMESTAMPTZ    NOT NULL,
    end_time    TIMESTAMPTZ    NOT NULL,
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    CHECK (end_time > start_time)
);

CREATE INDEX IF NOT EXISTS idx_flash_sale_slots_product ON flash_sale_slots(product_id);
CREATE INDEX IF NOT EXISTS idx_flash_sale_slots_time ON flash_sale_slots(start_time, end_time);

CREATE TABLE IF NOT EXISTS orders (
    id                 SERIAL PRIMARY KEY,
    user_id            INTEGER        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id         INTEGER        NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    flash_sale_slot_id INTEGER        REFERENCES flash_sale_slots(id),
    quantity           INTEGER        NOT NULL CHECK (quantity > 0),
    total_price        NUMERIC(14, 2) NOT NULL CHECK (total_price >= 0),
    status             VARCHAR(20)    NOT NULL DEFAULT 'pending',
    created_at         TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

-- Tabel Outbox Pattern (Reliable Event Publishing)
CREATE TABLE IF NOT EXISTS outbox_events (
    id           BIGSERIAL PRIMARY KEY,
    aggregate_id VARCHAR(100) NOT NULL,
    event_type   VARCHAR(100) NOT NULL,
    payload      JSONB        NOT NULL,
    status       VARCHAR(20)  NOT NULL DEFAULT 'PENDING', -- PENDING, PROCESSED, FAILED
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_outbox_events_status ON outbox_events(status, created_at);
