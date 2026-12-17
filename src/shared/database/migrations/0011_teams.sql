-- The task whose agent leads this one; empty for a task of its own.
ALTER TABLE tasks ADD COLUMN lead_task_id TEXT REFERENCES tasks (id) ON DELETE SET NULL;

CREATE INDEX tasks_by_lead ON tasks (lead_task_id);

-- What the agents of a team told each other is ready, or failed.
CREATE TABLE team_signals (
    lead_task_id TEXT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    failed INTEGER NOT NULL DEFAULT 0,
    message TEXT NOT NULL DEFAULT '',
    from_task_id TEXT NOT NULL,
    raised_at TEXT NOT NULL,
    PRIMARY KEY (lead_task_id, name)
);

-- The tasks to tell once a signal is raised.
CREATE TABLE team_signal_waits (
    lead_task_id TEXT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    task_id TEXT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    PRIMARY KEY (lead_task_id, name, task_id)
);

-- Messages kept until the agent of the task can take them. A newer message
-- about the same subject replaces the older one.
CREATE TABLE team_messages (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    subject TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (task_id, subject)
);
