-- Every move of a task between the stages of a workflow, with the names the
-- stages had then. A row that stays in its stage tells of checks, or of a task
-- that changed hands.
CREATE TABLE workflow_moves (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id TEXT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    workflow_id TEXT NOT NULL,
    from_stage_id TEXT NOT NULL,
    from_stage TEXT NOT NULL,
    to_stage_id TEXT NOT NULL,
    to_stage TEXT NOT NULL,
    moved_at TEXT NOT NULL,
    moved_by TEXT NOT NULL,
    report TEXT NOT NULL,
    -- The conversation of the agent when the task left the stage.
    session_id TEXT NOT NULL,
    provider_identifier TEXT NOT NULL,
    checks TEXT NOT NULL,
    output TEXT NOT NULL,
    -- Whether the task went to the user for having come back too often.
    stopped INTEGER NOT NULL
);

CREATE INDEX workflow_moves_by_task ON workflow_moves (task_id, id);
