-- The projects where an agent ran in a sandbox. Kept apart from the sessions:
-- what such an agent wrote in the repository outlives its session and its task.
CREATE TABLE sandboxed_projects (
    project_id TEXT PRIMARY KEY REFERENCES projects (id) ON DELETE CASCADE
);

INSERT INTO sandboxed_projects (project_id)
SELECT DISTINCT tasks.project_id FROM agent_sessions JOIN tasks ON tasks.id = agent_sessions.task_id
WHERE agent_sessions.sandbox = 'on';
