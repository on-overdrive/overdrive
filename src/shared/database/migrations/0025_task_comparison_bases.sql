-- The branch a task compares its changes with, when it is not that of its
-- project.
CREATE TABLE task_comparison_bases (
    task_id TEXT PRIMARY KEY REFERENCES tasks (id) ON DELETE CASCADE,
    branch TEXT NOT NULL
);
