-- What bringing the latest base into the branch gave before the checks, as
-- JSON; empty when the stage does not ask for it.
ALTER TABLE workflow_moves ADD COLUMN base TEXT NOT NULL DEFAULT '';
