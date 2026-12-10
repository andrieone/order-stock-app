-- Initial data so the app is usable right after setup.
-- ON CONFLICT keeps the seed safe to re-run.
INSERT INTO users (name, email) VALUES
    ('Budi Santoso', 'budi@example.com'),
    ('Siti Rahayu',  'siti@example.com'),
    ('Made Wirawan', 'made@example.com')
ON CONFLICT (email) DO NOTHING;

-- Prices in IDR. "USB-C Cable" has low stock to demo the insufficient-stock rule.
INSERT INTO products (sku, name, price, stock) VALUES
    ('KB-001',  'Mechanical Keyboard', 750000,  10),
    ('MS-001',  'Wireless Mouse',      250000,  25),
    ('MN-001',  '24" Monitor',         1850000, 5),
    ('HS-001',  'Gaming Headset',      450000,  8),
    ('CB-001',  'USB-C Cable',         50000,   2)
ON CONFLICT (sku) DO NOTHING;
