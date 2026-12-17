-- A workspace can hold several agents: these name the one that leads, waits
-- or is written to, by its terminal; empty for the first one.
ALTER TABLE tasks ADD COLUMN lead_terminal_id TEXT NOT NULL DEFAULT '';
ALTER TABLE team_signal_waits ADD COLUMN terminal_id TEXT NOT NULL DEFAULT '';
ALTER TABLE team_messages ADD COLUMN terminal_id TEXT NOT NULL DEFAULT '';
