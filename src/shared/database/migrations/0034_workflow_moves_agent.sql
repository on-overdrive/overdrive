-- The agent of the task when it happened. Earlier lines tell it when they kept
-- its conversation; it stays empty, for not known, in the others.
ALTER TABLE workflow_moves ADD COLUMN agent TEXT NOT NULL DEFAULT '';
UPDATE workflow_moves SET agent = provider_identifier;

-- The history of every task is read by time, and by agent.
CREATE INDEX workflow_moves_by_time ON workflow_moves (moved_at, id);
CREATE INDEX workflow_moves_by_agent ON workflow_moves (agent, moved_at, id);
