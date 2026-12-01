ALTER TABLE pharmacies
  DROP CONSTRAINT IF EXISTS pharmacies_name_check_not_empty;

ALTER TABLE pharmacies
  DROP CONSTRAINT IF EXISTS pharmacies_owner_id_name_unique;

ALTER TABLE pharmacies
  ALTER COLUMN name TYPE text;