package bots

import (
	"bufio"
	"encoding/json"
	"os"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// maximumSearchedConversations bounds how many transcripts a search reads,
	// the latest first.
	maximumSearchedConversations = 200
	// maximumSearchedBytes bounds how much of a transcript is read.
	maximumSearchedBytes = 8 * 1024 * 1024
	// maximumSearchedLine bounds a line of a transcript; a longer one, such as
	// the output of a tool, is skipped.
	maximumSearchedLine = 2 * 1024 * 1024
	// maximumMatches bounds the matches returned.
	maximumMatches = 50
	// excerptRadius is how many characters an excerpt keeps on each side of
	// the first word found.
	excerptRadius = 60
	maximumQuery  = 200
)

// ConversationMatch is a conversation whose title or messages hold the words
// searched for.
type ConversationMatch struct {
	TerminalID string `json:"terminalId"`
	Title      string `json:"title"`
	// Excerpt is a short piece of the text around the first word found.
	Excerpt string `json:"excerpt"`
	// InMessages tells that the messages hold the words, not only the title.
	InMessages     bool      `json:"inMessages"`
	LastActivityAt time.Time `json:"lastActivityAt"`
}

// SearchConversations finds the conversations of a bot whose title and
// messages together hold all the words of the query, the latest first. It
// reads the transcripts the agent keeps, within limits: the latest 200
// conversations, the first 8 MB of each, and 50 matches.
func (service *Service) SearchConversations(botID string, query string) ([]ConversationMatch, error) {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return []ConversationMatch{}, nil
	}
	if utf8.RuneCountInString(query) > maximumQuery {
		return nil, failures.New(failures.KindInvalidInput, "the search holds at most 200 characters")
	}
	bot, err := service.bot(botID)
	if err != nil {
		return nil, err
	}
	conversations, err := service.Conversations(botID)
	if err != nil {
		return nil, err
	}
	sessions, err := service.sessions.List(bot.TaskID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(conversations, func(first, second int) bool {
		return conversations[first].LastActivityAt.After(conversations[second].LastActivityAt)
	})
	matches := []ConversationMatch{}
	for position, conversation := range conversations {
		if position >= maximumSearchedConversations || len(matches) >= maximumMatches {
			break
		}
		messages := ""
		for _, session := range sessions {
			if session.ID == conversation.SessionID {
				if path := service.transcriptOf(session); path != "" {
					messages = readMessages(path)
				}
			}
		}
		if match, found := matchConversation(conversation, messages, words); found {
			matches = append(matches, match)
		}
	}
	return matches, nil
}

// matchConversation tells whether the words are all in the title and the
// messages, and where to take the excerpt.
func matchConversation(conversation Conversation, messages string, words []string) (ConversationMatch, bool) {
	title := strings.ToLower(conversation.Title)
	text := strings.ToLower(messages)
	inTitle, inMessages := false, false
	for _, word := range words {
		switch {
		case strings.Contains(title, word):
			inTitle = true
		case strings.Contains(text, word):
			inMessages = true
		default:
			return ConversationMatch{}, false
		}
	}
	match := ConversationMatch{
		TerminalID: conversation.TerminalID, Title: conversation.Title, InMessages: inMessages, LastActivityAt: conversation.LastActivityAt,
	}
	if inMessages || !inTitle {
		match.Excerpt = excerptOf(messages, words)
	} else {
		match.Excerpt = conversation.Title
	}
	return match, true
}

// excerptOf takes a short piece of the text around the first of the words.
func excerptOf(text string, words []string) string {
	runes := []rune(text)
	lowered := make([]rune, len(runes))
	for position, character := range runes {
		lowered[position] = unicode.ToLower(character)
	}
	haystack := string(lowered)
	start := -1
	for _, word := range words {
		if offset := strings.Index(haystack, word); offset >= 0 {
			position := utf8.RuneCountInString(haystack[:offset])
			if start < 0 || position < start {
				start = position
			}
		}
	}
	if start < 0 {
		return ""
	}
	from, to := max(start-excerptRadius, 0), min(start+excerptRadius, len(runes))
	excerpt := strings.Join(strings.Fields(string(runes[from:to])), " ")
	if from > 0 {
		excerpt = "…" + excerpt
	}
	if to < len(runes) {
		excerpt += "…"
	}
	return excerpt
}

// messageKeys are the keys whose text the transcripts of the agents hold the
// messages in.
var messageKeys = map[string]bool{"text": true, "content": true}

// readMessages gathers the text of the messages of a transcript, which holds
// one JSON document per line, whichever agent wrote it. What cannot be read
// is skipped.
func readMessages(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumSearchedLine)
	var builder strings.Builder
	for scanner.Scan() && builder.Len() < maximumSearchedBytes {
		var document any
		if json.Unmarshal(scanner.Bytes(), &document) == nil {
			collectText(document, &builder)
		}
	}
	return builder.String()
}

func collectText(value any, builder *strings.Builder) {
	switch typed := value.(type) {
	case map[string]any:
		for key, inner := range typed {
			if text, isText := inner.(string); isText && messageKeys[key] {
				builder.WriteString(text)
				builder.WriteString("\n")
			} else {
				collectText(inner, builder)
			}
		}
	case []any:
		for _, inner := range typed {
			collectText(inner, builder)
		}
	}
}
