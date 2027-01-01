-- What the user tests of a task in a stage of theirs: the cases as JSON, and
-- the state of the work they are about.
CREATE TABLE workflow_tests (
    task_id TEXT PRIMARY KEY REFERENCES tasks (id) ON DELETE CASCADE,
    state TEXT NOT NULL,
    writer TEXT NOT NULL,
    written_at TEXT NOT NULL,
    nothing_to_test TEXT NOT NULL,
    problem TEXT NOT NULL,
    cases TEXT NOT NULL,
    -- The commit the last list was written for, to tell what changed since.
    written_for TEXT NOT NULL,
    -- Tells the work the results are about from another one.
    fingerprint TEXT NOT NULL
);
