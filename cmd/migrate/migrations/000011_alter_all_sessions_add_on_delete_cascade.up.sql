-- owner_sessions
ALTER TABLE owner_sessions
DROP CONSTRAINT IF EXISTS owner_sessions_owner_id_fkey;

ALTER TABLE owner_sessions
ADD CONSTRAINT owner_sessions_owner_id_fkey
FOREIGN KEY (owner_id)
REFERENCES owners(id)
ON DELETE CASCADE;

-- user_sessions
ALTER TABLE user_sessions
DROP CONSTRAINT IF EXISTS user_sessions_user_id_fkey;

ALTER TABLE user_sessions
ADD CONSTRAINT user_sessions_user_id_fkey
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE CASCADE;

-- pharmacy_sessions
ALTER TABLE pharmacy_sessions
DROP CONSTRAINT IF EXISTS pharmacy_sessions_pharmacy_id_fkey;

ALTER TABLE pharmacy_sessions
ADD CONSTRAINT pharmacy_sessions_pharmacy_id_fkey
FOREIGN KEY (pharmacy_id)
REFERENCES pharmacies(id)
ON DELETE CASCADE;