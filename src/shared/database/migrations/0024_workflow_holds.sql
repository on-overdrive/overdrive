-- Why a task in a stage of an agent does not move on, and what its agent was
-- not told yet, as JSON; empty when nothing is owed.
CREATE TABLE workflow_holds (
    task_id TEXT PRIMARY KEY REFERENCES tasks (id) ON DELETE CASCADE,
    workflow_id TEXT NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    stage_id TEXT NOT NULL,
    reason TEXT NOT NULL,
    detail TEXT NOT NULL,
    owed TEXT NOT NULL,
    held_at TEXT NOT NULL
);
