-- Whether the checks ran outside the sandbox of the agent, as the user allowed.
ALTER TABLE workflow_moves ADD COLUMN unconfined INTEGER NOT NULL DEFAULT 0;
