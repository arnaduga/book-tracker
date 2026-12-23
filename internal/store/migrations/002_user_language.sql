-- Per-user UI language override. NULL means "follow the browser".
ALTER TABLE users ADD COLUMN language TEXT CHECK (language IS NULL OR language IN ('fr', 'en'));
