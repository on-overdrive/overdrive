package usage

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"strings"
	"time"

	// The pure Go driver, as the database of Overdrive uses.
	_ "modernc.org/sqlite"
)

// agentCacheLifetime is how long the agents other than Claude Code keep a
// conversation cached, at the least: their transcripts do not tell.
const agentCacheLifetime = 5 * time.Minute

// openCodeReadOnly opens the database of OpenCode without changing it.
const openCodeReadOnly = "?mode=ro&_pragma=busy_timeout(1000)"

type codexTokenLine struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Payload   struct {
		Type string `json:"type"`
		Info *struct {
			LastTokenUsage struct {
				// InputTokens counts the cached tokens too.
				InputTokens int `json:"input_tokens"`
			} `json:"last_token_usage"`
			ModelContextWindow int `json:"model_context_window"`
		} `json:"info"`
	} `json:"payload"`
}

// ReadCodexConversation reads the latest request of a Codex session from its
// rollout, where each request ends with a count of its tokens.
func ReadCodexConversation(path string) (Conversation, bool) {
	lines := tailLines(path)
	for position := len(lines) - 1; position >= 0; position-- {
		var line codexTokenLine
		if json.Unmarshal(lines[position], &line) != nil || line.Type != "event_msg" || line.Payload.Type != "token_count" || line.Payload.Info == nil {
			continue
		}
		return Conversation{
			CacheExpiresAt: line.Timestamp.Add(agentCacheLifetime),
			ContextTokens:  line.Payload.Info.LastTokenUsage.InputTokens,
			ContextWindow:  line.Payload.Info.ModelContextWindow,
		}, true
	}
	return Conversation{}, false
}

type piLine struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Message   struct {
		Role  string `json:"role"`
		Usage *struct {
			Input      int `json:"input"`
			CacheRead  int `json:"cacheRead"`
			CacheWrite int `json:"cacheWrite"`
		} `json:"usage"`
	} `json:"message"`
}

// ReadPiConversation reads the latest reply of a pi session from its
// transcript, each reply carrying the tokens of its request.
func ReadPiConversation(path string) (Conversation, bool) {
	lines := tailLines(path)
	for position := len(lines) - 1; position >= 0; position-- {
		var line piLine
		if json.Unmarshal(lines[position], &line) != nil || line.Type != "message" || line.Message.Role != "assistant" || line.Message.Usage == nil {
			continue
		}
		usage := line.Message.Usage
		return Conversation{
			CacheExpiresAt: line.Timestamp.Add(agentCacheLifetime),
			ContextTokens:  usage.Input + usage.CacheRead + usage.CacheWrite,
		}, true
	}
	return Conversation{}, false
}

type openCodeMessage struct {
	Role string `json:"role"`
	Time struct {
		// Completed is in milliseconds since the epoch.
		Completed int64 `json:"completed"`
	} `json:"time"`
	Tokens struct {
		Input int `json:"input"`
		Cache struct {
			Read  int `json:"read"`
			Write int `json:"write"`
		} `json:"cache"`
	} `json:"tokens"`
}

// openCodeRecentMessages bounds the replies read to find one with tokens: a
// reply cut short counts none.
const openCodeRecentMessages = 20

// ReadOpenCodeConversation reads the latest reply of an OpenCode session from
// the database OpenCode keeps its sessions in.
func ReadOpenCodeConversation(databasePath string, sessionIdentifier string) (Conversation, bool) {
	if databasePath == "" || sessionIdentifier == "" {
		return Conversation{}, false
	}
	connection, err := sql.Open("sqlite", "file:"+(&url.URL{Path: databasePath}).EscapedPath()+openCodeReadOnly)
	if err != nil {
		return Conversation{}, false
	}
	defer func() { _ = connection.Close() }()
	rows, err := connection.Query(`SELECT data FROM message WHERE session_id = ? ORDER BY time_created DESC LIMIT ?`, sessionIdentifier, openCodeRecentMessages)
	if err != nil {
		return Conversation{}, false
	}
	defer rows.Close()
	for rows.Next() {
		var data string
		var message openCodeMessage
		if rows.Scan(&data) != nil || json.Unmarshal([]byte(data), &message) != nil || message.Role != "assistant" {
			continue
		}
		tokens := message.Tokens.Input + message.Tokens.Cache.Read + message.Tokens.Cache.Write
		if tokens == 0 || message.Time.Completed == 0 {
			continue
		}
		return Conversation{
			CacheExpiresAt: time.UnixMilli(message.Time.Completed).Add(agentCacheLifetime),
			ContextTokens:  tokens,
		}, true
	}
	return Conversation{}, false
}

// OpenCodeDigestTexts returns the texts of an OpenCode session, oldest first,
// each with the role that wrote it, for a digest of the conversation.
func OpenCodeDigestTexts(databasePath string, sessionIdentifier string) ([][2]string, bool) {
	if databasePath == "" || sessionIdentifier == "" {
		return nil, false
	}
	connection, err := sql.Open("sqlite", "file:"+(&url.URL{Path: databasePath}).EscapedPath()+openCodeReadOnly)
	if err != nil {
		return nil, false
	}
	defer func() { _ = connection.Close() }()
	rows, err := connection.Query(`SELECT json_extract(m.data, '$.role'), json_extract(p.data, '$.text')
		FROM part p JOIN message m ON m.id = p.message_id
		WHERE p.session_id = ? AND json_extract(p.data, '$.type') = 'text'
		AND coalesce(json_extract(p.data, '$.synthetic'), 0) = 0
		ORDER BY p.time_created, p.id`, sessionIdentifier)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	var texts [][2]string
	for rows.Next() {
		var role, text sql.NullString
		if rows.Scan(&role, &text) != nil || strings.TrimSpace(text.String) == "" {
			continue
		}
		texts = append(texts, [2]string{role.String, text.String})
	}
	return texts, len(texts) > 0
}
