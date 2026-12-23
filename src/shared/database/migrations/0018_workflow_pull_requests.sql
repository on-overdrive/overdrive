-- The last state read of the pull request of a task, so that opening or
-- merging it moves the task once.
CREATE TABLE workflow_pull_requests (
    task_id TEXT PRIMARY KEY REFERENCES tasks (id) ON DELETE CASCADE,
    state TEXT NOT NULL
);
