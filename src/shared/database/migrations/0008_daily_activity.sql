CREATE TABLE daily_activity (
    day TEXT NOT NULL,
    source TEXT NOT NULL,
    sessions INTEGER NOT NULL DEFAULT 0,
    commits INTEGER NOT NULL DEFAULT 0,
    lines_added INTEGER NOT NULL DEFAULT 0,
    lines_removed INTEGER NOT NULL DEFAULT 0,
    pull_requests_opened INTEGER NOT NULL DEFAULT 0,
    pull_requests_merged INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (day, source)
);

CREATE TABLE activity_readings (
    source TEXT PRIMARY KEY,
    read_at TEXT NOT NULL
);
