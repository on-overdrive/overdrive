-- The model and the effort chosen for one session; empty for those of its kind
-- of work.
ALTER TABLE agent_sessions ADD COLUMN model TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_sessions ADD COLUMN effort TEXT NOT NULL DEFAULT '';
