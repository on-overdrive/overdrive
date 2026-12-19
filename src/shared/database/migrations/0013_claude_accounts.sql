-- The Claude account a project works with, and the one each session ran
-- with; empty for the default account of Claude Code.
ALTER TABLE projects ADD COLUMN claude_account TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_sessions ADD COLUMN account TEXT NOT NULL DEFAULT '';
