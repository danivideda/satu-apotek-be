-- Make name case-insensitive (same pattern as owners.email)
ALTER TABLE pharmacies
  ALTER COLUMN name TYPE citext;

-- Make unique pharmacy name per owner (case-insensitive)
ALTER TABLE pharmacies
  ADD CONSTRAINT pharmacies_owner_id_name_unique UNIQUE (owner_id, name);

-- Reject empty / whitespace-only names
ALTER TABLE pharmacies
  ADD CONSTRAINT pharmacies_name_check_not_empty CHECK (btrim(name::text) != '');