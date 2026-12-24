-- Whether other readers may see this user's reads and statistics (default: shared, as before).
ALTER TABLE users ADD COLUMN share_reads INTEGER NOT NULL DEFAULT 1;
