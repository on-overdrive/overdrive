CREATE TABLE ssh_connections (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE COLLATE NOCASE,
    host TEXT NOT NULL,
    user_name TEXT NOT NULL DEFAULT '',
    port INTEGER NOT NULL DEFAULT 0,
    identity_file TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

-- A grant lets the agents of one task, or of every task of one project, use a
-- connection without asking again.
CREATE TABLE ssh_grants (
    id TEXT PRIMARY KEY,
    connection_id TEXT NOT NULL REFERENCES ssh_connections (id) ON DELETE CASCADE,
    task_id TEXT REFERENCES tasks (id) ON DELETE CASCADE,
    project_id TEXT REFERENCES projects (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    CHECK ((task_id IS NULL) <> (project_id IS NULL))
);
