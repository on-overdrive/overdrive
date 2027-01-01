package conversations

import (
	"os"
	"slices"
	"strings"
)

const (
	// digestBudget bounds the digest of a conversation, in characters: about
	// five thousand tokens, a small share of what resuming would read again.
	digestBudget = 20_000
	// digestMessageLimit bounds each message, so one long reply does not
	// take the whole digest.
	digestMessageLimit = 2_500
)

// Digest returns the end of a conversation as Markdown: what the user asked
// and what the agent answered, without its reasoning and tools. It is built
// from the transcript, without asking any model. It reports false for agents
// whose transcript cannot be read.
func Digest(providerIdentifier string, transcriptPath string) (string, bool) {
	read, supported := readers[providerIdentifier]
	if !supported || transcriptPath == "" {
		return "", false
	}
	file, err := os.Open(transcriptPath)
	if err != nil {
		return "", false
	}
	defer func() { _ = file.Close() }()
	messages, err := read(file)
	if err != nil {
		return "", false
	}
	return DigestOf(messages)
}

// DigestOf returns the end of the messages as Markdown, newest last.
func DigestOf(messages []Message) (string, bool) {
	var entries []string
	used := 0
	for position := len(messages) - 1; position >= 0 && used < digestBudget; position-- {
		message := messages[position]
		speaker := ""
		switch message.Role {
		case RoleUser:
			speaker = "User"
		case RoleAssistant:
			speaker = "Agent"
		default:
			continue
		}
		var texts []string
		for _, part := range message.Parts {
			if part.Kind == PartText && strings.TrimSpace(part.Text) != "" {
				texts = append(texts, strings.TrimSpace(part.Text))
			}
		}
		if len(texts) == 0 {
			continue
		}
		text := strings.Join(texts, "\n\n")
		if len(text) > digestMessageLimit {
			text = text[:digestMessageLimit] + " […]"
		}
		entry := "**" + speaker + ":** " + text
		entries = append(entries, entry)
		used += len(entry)
	}
	if len(entries) == 0 {
		return "", false
	}
	slices.Reverse(entries)
	return strings.Join(entries, "\n\n"), true
}

// FirstPrompt returns the first thing the user wrote in a conversation, from
// its transcript. It reports false when there is none yet, or the transcript
// cannot be read.
func FirstPrompt(providerIdentifier string, transcriptPath string) (string, bool) {
	read, supported := readers[providerIdentifier]
	if !supported || transcriptPath == "" {
		return "", false
	}
	file, err := os.Open(transcriptPath)
	if err != nil {
		return "", false
	}
	defer func() { _ = file.Close() }()
	messages, err := read(file)
	if err != nil {
		return "", false
	}
	for _, message := range messages {
		if message.Role != RoleUser {
			continue
		}
		for _, part := range message.Parts {
			if part.Kind == PartText && strings.TrimSpace(part.Text) != "" {
				return strings.TrimSpace(part.Text), true
			}
		}
	}
	return "", false
}
