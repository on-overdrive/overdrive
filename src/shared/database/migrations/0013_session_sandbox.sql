-- Whether the agent of a session ran in a sandbox: "on", "off", or empty for
-- a session recorded before, which follows the options of its agent.
ALTER TABLE agent_sessions ADD COLUMN sandbox TEXT NOT NULL DEFAULT '';
