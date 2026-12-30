-- The moves outlive their task, for the figures of its workflow: the table is
-- made again without the reference that deleted them with it.
CREATE TABLE kept_workflow_moves (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_id TEXT NOT NULL,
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
    stopped INTEGER NOT NULL,
    base TEXT NOT NULL DEFAULT ''
);
INSERT INTO kept_workflow_moves (id, task_id, workflow_id, from_stage_id, from_stage, to_stage_id, to_stage, moved_at, moved_by,
        report, session_id, provider_identifier, checks, output, stopped, base)
    SELECT id, task_id, workflow_id, from_stage_id, from_stage, to_stage_id, to_stage, moved_at, moved_by,
        report, session_id, provider_identifier, checks, output, stopped, base
    FROM workflow_moves;
DROP TABLE workflow_moves;
ALTER TABLE kept_workflow_moves RENAME TO workflow_moves;

CREATE INDEX workflow_moves_by_task ON workflow_moves (task_id, id);
CREATE INDEX workflow_moves_by_workflow ON workflow_moves (workflow_id);

-- What was said and printed goes with the task: its stages and times stay.
CREATE TRIGGER workflow_moves_of_removed_task AFTER DELETE ON tasks
BEGIN
    UPDATE workflow_moves SET report = '', session_id = '', output = '', base = '' WHERE task_id = OLD.id;
END;

-- Nothing shows the moves of a task and a workflow that are both gone.
CREATE TRIGGER workflow_moves_of_removed_workflow AFTER DELETE ON workflows
BEGIN
    DELETE FROM workflow_moves WHERE workflow_id = OLD.id AND task_id NOT IN (SELECT id FROM tasks);
END;
