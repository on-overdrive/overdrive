-- When a workflow last changed, empty for one still as it was added; whether
-- it is a favorite; and whether it is closed: out of the factory, to open again.
ALTER TABLE workflows ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';
ALTER TABLE workflows ADD COLUMN favorite INTEGER NOT NULL DEFAULT 0;
ALTER TABLE workflows ADD COLUMN closed INTEGER NOT NULL DEFAULT 0;

-- Nothing tells which of those that exist were changed: none may be lost.
UPDATE workflows SET updated_at = created_at;
