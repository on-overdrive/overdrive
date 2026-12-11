package usage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// maximumTranscriptLine bounds a line of a transcript, which can hold a
// large tool result.
const maximumTranscriptLine = 16 * 1024 * 1024

// Tokens counts the tokens Claude Code used in a window, by kind.
type Tokens struct {
	Input         int64 `json:"input"`
	Output        int64 `json:"output"`
	CacheCreation int64 `json:"cacheCreation"`
	CacheRead     int64 `json:"cacheRead"`
	Total         int64 `json:"total"`
	// APICost is what these tokens would have cost at the API prices, in
	// dollars, leaving out the tokens of a model without a known price.
	APICost float64 `json:"apiCost"`
	// UnpricedTokens counts the tokens left out of the cost.
	UnpricedTokens int64 `json:"unpricedTokens"`
}

type transcriptEntry struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	RequestID string    `json:"requestId"`
	Message   struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage struct {
			InputTokens         int64 `json:"input_tokens"`
			OutputTokens        int64 `json:"output_tokens"`
			CacheCreationTokens int64 `json:"cache_creation_input_tokens"`
			CacheReadTokens     int64 `json:"cache_read_input_tokens"`
			CacheCreation       struct {
				LongTokens int64 `json:"ephemeral_1h_input_tokens"`
			} `json:"cache_creation"`
			Speed string `json:"speed"`
		} `json:"usage"`
	} `json:"message"`
}

// answer is the usage of one answer of Claude Code.
type answer struct {
	at    time.Time
	model string
	usage Tokens
	// cost is the price of the answer through the API, in dollars.
	cost   float64
	priced bool
}

// readAnswers reads the transcripts changed since a moment and returns the
// answers given since then. An answer written on several lines counts once.
func readAnswers(projectsDirectory string, since time.Time) []answer {
	answers := []answer{}
	files, _ := filepath.Glob(filepath.Join(projectsDirectory, "*", "*.jsonl"))
	seen := map[string]bool{}
	for _, file := range files {
		if info, err := os.Stat(file); err != nil || info.ModTime().Before(since) {
			continue
		}
		answers = readTranscript(file, since, seen, answers)
	}
	return answers
}

func readTranscript(file string, since time.Time, seen map[string]bool, answers []answer) []answer {
	handle, err := os.Open(file)
	if err != nil {
		return answers
	}
	defer handle.Close()
	scanner := bufio.NewScanner(handle)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumTranscriptLine)
	for scanner.Scan() {
		line := scanner.Bytes()
		if !strings.Contains(string(line), `"usage"`) {
			continue
		}
		var entry transcriptEntry
		if json.Unmarshal(line, &entry) != nil || entry.Type != "assistant" || entry.Timestamp.Before(since) {
			continue
		}
		key := entry.Message.ID + ":" + entry.RequestID
		if entry.Message.ID != "" && seen[key] {
			continue
		}
		seen[key] = true
		usage := entry.Message.Usage
		tokens := Tokens{
			Input:         usage.InputTokens,
			Output:        usage.OutputTokens,
			CacheCreation: usage.CacheCreationTokens,
			CacheRead:     usage.CacheReadTokens,
		}
		cost, priced := costOf(entry.Message.Model, usage.Speed, tokens, usage.CacheCreation.LongTokens)
		answers = append(answers, answer{at: entry.Timestamp, model: entry.Message.Model, usage: tokens, cost: cost, priced: priced})
	}
	return answers
}

// tokensSince adds up the usage of the answers given since a moment.
func tokensSince(answers []answer, since time.Time) Tokens {
	tokens := Tokens{}
	for _, each := range answers {
		if each.at.Before(since) {
			continue
		}
		tokens.Input += each.usage.Input
		tokens.Output += each.usage.Output
		tokens.CacheCreation += each.usage.CacheCreation
		tokens.CacheRead += each.usage.CacheRead
		if each.priced {
			tokens.APICost += each.cost
		} else {
			tokens.UnpricedTokens += each.usage.Input + each.usage.Output + each.usage.CacheCreation + each.usage.CacheRead
		}
	}
	tokens.Total = tokens.Input + tokens.Output + tokens.CacheCreation + tokens.CacheRead
	return tokens
}

// localActivity is when Claude Code worked on this computer, from its
// transcripts, whether Overdrive ran it or not.
type localActivity struct {
	answers []answer
}

// between weighs the work done in a span: each answer counts for what it
// wrote, and at least one token so that a short answer still counts.
func (activity *localActivity) between(from time.Time, to time.Time) float64 {
	weight := 0.0
	for _, each := range activity.answers {
		if !each.at.Before(from) && each.at.Before(to) {
			weight += float64(each.usage.Output + 1)
		}
	}
	return weight
}

// FolderTokens adds up the tokens Claude Code used in every conversation it
// held in a folder, and those used since a moment.
func FolderTokens(projectsDirectory string, folder string, since time.Time) (Tokens, Tokens) {
	if projectsDirectory == "" || folder == "" {
		return Tokens{}, Tokens{}
	}
	// Claude Code keeps the transcripts of a folder under its path, each
	// character other than a letter or a digit turned into a dash.
	name := strings.Map(func(character rune) rune {
		if character < 128 && (character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9') {
			return character
		}
		return '-'
	}, folder)
	files, _ := filepath.Glob(filepath.Join(projectsDirectory, name, "*.jsonl"))
	answers := []answer{}
	seen := map[string]bool{}
	for _, file := range files {
		answers = readTranscript(file, time.Time{}, seen, answers)
	}
	return tokensSince(answers, time.Time{}), tokensSince(answers, since)
}
