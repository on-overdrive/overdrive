-- A command the agents of a project may run outside their sandbox without
-- asking again. The directory is relative to the worktree, or absolute outside it.
CREATE TABLE sandbox_grants (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    command TEXT NOT NULL,
    directory TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (project_id, command, directory)
);
