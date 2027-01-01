package onboarding

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"time"

	// The pure Go driver, as the database of Overdrive uses.
	_ "modernc.org/sqlite"
)

// OpenCodeSessions reads the sessions OpenCode keeps in its database, the
// top level ones only: subagents run inside them.
func OpenCodeSessions(databasePath string) Source {
	return func() ([]FoundSession, error) {
		if _, err := os.Stat(databasePath); os.IsNotExist(err) {
			return nil, nil
		}
		connection, err := sql.Open("sqlite", "file:"+(&url.URL{Path: databasePath}).EscapedPath()+"?mode=ro&_pragma=busy_timeout(2000)")
		if err != nil {
			return nil, fmt.Errorf("opening the OpenCode database: %w", err)
		}
		defer func() { _ = connection.Close() }()
		rows, err := connection.Query(`SELECT id, directory, time_created, time_updated FROM session
			WHERE parent_id IS NULL AND time_archived IS NULL`)
		if err != nil {
			return nil, fmt.Errorf("reading the OpenCode sessions: %w", err)
		}
		defer rows.Close()
		sessions := []FoundSession{}
		for rows.Next() {
			var session FoundSession
			var created, updated int64
			if err := rows.Scan(&session.Identifier, &session.Directory, &created, &updated); err != nil {
				return nil, fmt.Errorf("reading an OpenCode session: %w", err)
			}
			session.ProviderIdentifier = OpenCode
			session.StartedAt = time.UnixMilli(created)
			session.UpdatedAt = time.UnixMilli(updated)
			sessions = append(sessions, session)
		}
		return sessions, rows.Err()
	}
}
