-- users
ALTER TABLE users
DROP CONSTRAINT IF EXISTS users_pharmacy_id_fkey;

ALTER TABLE users
ADD CONSTRAINT users_pharmacy_id_fkey
FOREIGN KEY (pharmacy_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;

-- pharmacy_sessions
ALTER TABLE pharmacy_sessions
DROP CONSTRAINT IF EXISTS pharmacy_sessions_pharmacy_id_fkey;

ALTER TABLE pharmacy_sessions
ADD CONSTRAINT pharmacy_sessions_pharmacy_id_fkey
FOREIGN KEY (pharmacy_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;

-- pharmacy_codes (column is apotek_id)
ALTER TABLE pharmacy_codes
DROP CONSTRAINT IF EXISTS pharmacy_codes_apotek_id_fkey;

ALTER TABLE pharmacy_codes
ADD CONSTRAINT pharmacy_codes_apotek_id_fkey
FOREIGN KEY (apotek_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;

-- product_categories
ALTER TABLE product_categories
DROP CONSTRAINT IF EXISTS product_categories_pharmacy_id_fkey;

ALTER TABLE product_categories
ADD CONSTRAINT product_categories_pharmacy_id_fkey
FOREIGN KEY (pharmacy_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;

-- product_units
ALTER TABLE product_units
DROP CONSTRAINT IF EXISTS product_units_pharmacy_id_fkey;

ALTER TABLE product_units
ADD CONSTRAINT product_units_pharmacy_id_fkey
FOREIGN KEY (pharmacy_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;

-- products
ALTER TABLE products
DROP CONSTRAINT IF EXISTS products_pharmacy_id_fkey;

ALTER TABLE products
ADD CONSTRAINT products_pharmacy_id_fkey
FOREIGN KEY (pharmacy_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;

-- sales
ALTER TABLE sales
DROP CONSTRAINT IF EXISTS sales_pharmacy_id_fkey;

ALTER TABLE sales
ADD CONSTRAINT sales_pharmacy_id_fkey
FOREIGN KEY (pharmacy_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;