-- The place of a worktree among those of its project, from 1 once the user
-- orders them. Worktrees created since stay at 0: they come first, newest first.
ALTER TABLE tasks ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
