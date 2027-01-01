-- The permission mode the agent of a session runs in, empty for a session
-- recorded before or an agent without modes; and whether the user chose it for
-- this conversation, which then keeps it when it resumes.
ALTER TABLE agent_sessions ADD COLUMN mode TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_sessions ADD COLUMN mode_chosen INTEGER NOT NULL DEFAULT 0;
