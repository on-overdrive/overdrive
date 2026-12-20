package claudecode

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
)

// remoteSessionPage is where a session under remote control shows on the web.
const remoteSessionPage = "https://claude.ai/code/"

// runningSession is what a Claude Code process tells about itself in its file
// of the sessions folder.
type runningSession struct {
	SessionID string `json:"sessionId"`
	ProcessID int    `json:"pid"`
	// BridgeSessionID names the session on the web while remote control is on.
	BridgeSessionID string `json:"bridgeSessionId"`
	UpdatedAt       int64  `json:"updatedAt"`
}

// RemoteSessionURL returns the page of a running session on claude.ai, empty
// while its remote control is off.
func (provider *Provider) RemoteSessionURL(sessionIdentifier string) string {
	session, found := provider.findRunningSession(sessionIdentifier)
	if !found || session.BridgeSessionID == "" {
		return ""
	}
	return remoteSessionPage + url.PathEscape(session.BridgeSessionID)
}

// findRunningSession returns what the process of a session tells about itself.
func (provider *Provider) findRunningSession(sessionIdentifier string) (runningSession, bool) {
	if sessionIdentifier == "" {
		return runningSession{}, false
	}
	paths := []string{}
	for _, folder := range provider.folders(provider.sessionsDirectory, "sessions") {
		matches, err := filepath.Glob(filepath.Join(folder, "*.json"))
		if err == nil {
			paths = append(paths, matches...)
		}
	}
	// A process that crashed leaves its file behind: the latest one tells.
	var latest runningSession
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			// The process ended since the folder was listed.
			continue
		}
		var session runningSession
		if json.Unmarshal(content, &session) != nil || session.SessionID != sessionIdentifier {
			continue
		}
		if latest.SessionID == "" || session.UpdatedAt > latest.UpdatedAt {
			latest = session
		}
	}
	return latest, latest.SessionID != ""
}
