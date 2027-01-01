-- The workflows of the factory: their stages and the links between them, as
-- JSON, since they are always read and saved whole.
CREATE TABLE workflows (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT '',
    stages TEXT NOT NULL,
    links TEXT NOT NULL,
    created_at TEXT NOT NULL
);

-- Where the user put a task. A task without a row follows its pull request.
CREATE TABLE workflow_placements (
    task_id TEXT PRIMARY KEY REFERENCES tasks (id) ON DELETE CASCADE,
    workflow_id TEXT NOT NULL REFERENCES workflows (id) ON DELETE CASCADE,
    stage_id TEXT NOT NULL,
    owner TEXT NOT NULL DEFAULT ''
);
