ALTER TABLE users
    ADD COLUMN IF NOT EXISTS is_super_admin BOOLEAN NOT NULL DEFAULT FALSE;

-- Users that already existed before that field will be changes.
-- valid accounts. New registrations start as not super admin.
UPDATE users SET is_super_admin = FALSE WHERE is_super_admin IS NULL;
