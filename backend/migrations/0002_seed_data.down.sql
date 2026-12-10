-- Removes all data (orders reference seeded users/products, so a partial
-- delete would violate foreign keys).
TRUNCATE order_items, orders, products, users RESTART IDENTITY;
