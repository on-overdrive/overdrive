package conversations

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// Summary tells a conversation apart from the others of a workspace.
type Summary struct {
	// Title is the name the user or the agent gave the conversation, else the
	// first thing the user wrote; empty when neither is known.
	Title string
	// LastPrompt is the last thing the user wrote, on one line.
	LastPrompt string
	// LastMessageAt is when the last message was written.
	LastMessageAt time.Time
}

// Summaries reads the summaries of transcripts, and remembers each until its
// transcript changes. The zero value is ready to use.
type Summaries struct {
	mutex sync.Mutex
	known map[string]knownSummary
}

type knownSummary struct {
	modifiedAt time.Time
	size       int64
	summary    Summary
	found      bool
}

// Of returns the summary of a transcript; false when it holds no message, or
// there is no such file. An agent whose transcripts are not understood gives
// the time of its file alone.
func (summaries *Summaries) Of(providerIdentifier string, transcriptPath string) (Summary, bool) {
	if transcriptPath == "" {
		return Summary{}, false
	}
	information, err := os.Stat(transcriptPath)
	if err != nil {
		return Summary{}, false
	}
	summaries.mutex.Lock()
	defer summaries.mutex.Unlock()
	known, exists := summaries.known[transcriptPath]
	if exists && known.modifiedAt.Equal(information.ModTime()) && known.size == information.Size() {
		return known.summary, known.found
	}
	known = knownSummary{modifiedAt: information.ModTime(), size: information.Size()}
	known.summary, known.found = summarize(providerIdentifier, transcriptPath, information.ModTime())
	if summaries.known == nil {
		summaries.known = map[string]knownSummary{}
	}
	summaries.known[transcriptPath] = known
	return known.summary, known.found
}

func summarize(providerIdentifier string, transcriptPath string, modifiedAt time.Time) (Summary, bool) {
	summary := Summary{LastMessageAt: modifiedAt}
	read, supported := readers[providerIdentifier]
	if !supported {
		return summary, true
	}
	content, err := os.ReadFile(transcriptPath)
	if err != nil {
		return Summary{}, false
	}
	// A line too long to read ends the reading: what comes before still tells.
	messages, _ := read(bytes.NewReader(content))
	if len(messages) == 0 {
		return Summary{}, false
	}
	firstPrompt, notice := "", ""
	for _, message := range messages {
		if at, err := time.Parse(time.RFC3339, message.Time); err == nil {
			summary.LastMessageAt = at
		}
		line := firstLine(textOf(message))
		if line == "" {
			continue
		}
		switch message.Role {
		case RoleUser:
			if firstPrompt == "" {
				firstPrompt = line
			}
			summary.LastPrompt = line
		case RoleNotice:
			if notice == "" {
				notice = line
			}
		}
	}
	for _, title := range []string{givenTitle(bytes.NewReader(content)), firstPrompt, notice} {
		if title != "" {
			summary.Title = title
			break
		}
	}
	return summary, true
}

func textOf(message Message) string {
	texts := []string{}
	for _, part := range message.Parts {
		if part.Kind == PartText {
			texts = append(texts, part.Text)
		}
	}
	return strings.Join(texts, "\n")
}

// givenTitle reads the title Claude Code keeps in a transcript, on lines of
// their own: the last the user chose, else the last it wrote itself.
func givenTitle(transcript io.Reader) string {
	custom, written := "", ""
	_ = eachLine(transcript, func(raw []byte) {
		if !bytes.Contains(raw, []byte(`Title"`)) {
			return
		}
		var line struct {
			CustomTitle string `json:"customTitle"`
			AITitle     string `json:"aiTitle"`
		}
		if json.Unmarshal(raw, &line) != nil {
			return
		}
		if line.CustomTitle != "" {
			custom = line.CustomTitle
		}
		if line.AITitle != "" {
			written = line.AITitle
		}
	})
	if custom != "" {
		return firstLine(custom)
	}
	return firstLine(written)
}
