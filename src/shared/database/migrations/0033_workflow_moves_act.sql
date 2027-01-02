-- What the user did with a task that stayed in its stage; empty for a move, and
-- for the lines written before it was kept.
ALTER TABLE workflow_moves ADD COLUMN act TEXT NOT NULL DEFAULT '';
