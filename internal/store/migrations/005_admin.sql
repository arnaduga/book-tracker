-- Role granted at sign-in from the identity provider's groups; refreshed on every login.
ALTER TABLE users ADD COLUMN is_admin INTEGER NOT NULL DEFAULT 0;
