-- The stage a task was in when its pull request opened while its agent worked:
-- the opening waits there for the end of the turn. Empty when none waits.
ALTER TABLE workflow_pull_requests ADD COLUMN opened_in TEXT NOT NULL DEFAULT '';
