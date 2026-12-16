-- What started a session: empty for the user, else schedule, bot or review.
ALTER TABLE agent_sessions ADD COLUMN work TEXT NOT NULL DEFAULT '';

-- Which task each conversation of an agent belongs to. It outlives the task,
-- and the sessions, which keep only the latest conversation after a /clear.
CREATE TABLE task_conversations (
    conversation TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    work TEXT NOT NULL DEFAULT ''
);

CREATE INDEX task_conversations_by_task ON task_conversations (task_id);

INSERT OR REPLACE INTO task_conversations (conversation, task_id)
    SELECT provider_session_identifier, task_id FROM agent_sessions
    WHERE provider_session_identifier != '' ORDER BY started_at;

CREATE TRIGGER task_conversation_started AFTER INSERT ON agent_sessions
WHEN NEW.provider_session_identifier != ''
BEGIN
    INSERT OR REPLACE INTO task_conversations (conversation, task_id, work)
    VALUES (NEW.provider_session_identifier, NEW.task_id, NEW.work);
END;

CREATE TRIGGER task_conversation_identified AFTER UPDATE OF provider_session_identifier ON agent_sessions
WHEN NEW.provider_session_identifier != ''
BEGIN
    INSERT OR REPLACE INTO task_conversations (conversation, task_id, work)
    VALUES (NEW.provider_session_identifier, NEW.task_id, NEW.work);
END;

-- The names of the tasks removed since, for the costs of their conversations.
CREATE TABLE removed_tasks (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    kind TEXT NOT NULL
);

CREATE TRIGGER task_removed BEFORE DELETE ON tasks
WHEN EXISTS (SELECT 1 FROM task_conversations WHERE task_id = OLD.id)
BEGIN
    INSERT OR REPLACE INTO removed_tasks (id, title, kind) VALUES (OLD.id, OLD.title, OLD.kind);
END;

-- The pull request each task merged.
CREATE TABLE merged_pull_requests (
    task_id TEXT PRIMARY KEY,
    number INTEGER NOT NULL,
    url TEXT NOT NULL,
    merged_at TEXT NOT NULL
);
