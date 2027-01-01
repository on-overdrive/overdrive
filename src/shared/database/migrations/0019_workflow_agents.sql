-- The agent of a task that a stage runs its own way: as it ran before any
-- stage changed it, and as it runs now, both as JSON.
CREATE TABLE workflow_agents (
    task_id TEXT PRIMARY KEY REFERENCES tasks (id) ON DELETE CASCADE,
    own TEXT NOT NULL,
    current TEXT NOT NULL
);
