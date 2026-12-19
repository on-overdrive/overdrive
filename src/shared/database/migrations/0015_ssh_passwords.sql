-- How a connection signs in: "key", "ask" for a password typed at each use, or
-- "saved" for one kept in the secret store of the system, never here.
ALTER TABLE ssh_connections ADD COLUMN authentication TEXT NOT NULL DEFAULT 'key';
