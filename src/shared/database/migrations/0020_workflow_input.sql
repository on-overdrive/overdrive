-- Where the tasks of a workflow come from, as JSON; empty for the user, by hand.
ALTER TABLE workflows ADD COLUMN input TEXT NOT NULL DEFAULT '';
