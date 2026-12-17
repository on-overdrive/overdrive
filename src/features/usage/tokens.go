package usage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// maximumTranscriptLine bounds a line of a transcript, which can hold a
// large tool result.
const maximumTranscriptLine = 16 * 1024 * 1024

// toolUseStopReason ends an answer that calls a tool and waits for its result.
const toolUseStopReason = "tool_use"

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
	Effort    string    `json:"effort"`
	SessionID string    `json:"sessionId"`
	Folder    string    `json:"cwd"`
	IsMeta    bool      `json:"isMeta"`
	// AITitle and CustomTitle name a conversation, on a line of their own.
	AITitle     string `json:"aiTitle"`
	CustomTitle string `json:"customTitle"`
	Message     struct {
		ID         string `json:"id"`
		Model      string `json:"model"`
		StopReason string `json:"stop_reason"`
		// Content is a text, or a list of blocks.
		Content json.RawMessage `json:"content"`
		Usage   struct {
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

// contentBlock is a block of a message: a call of a tool, its result or a text.
type contentBlock struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	ToolUseID string `json:"tool_use_id"`
}

// answer is the usage of one answer of Claude Code.
type answer struct {
	at time.Time
	// key identifies the answer in every transcript holding it; empty without
	// an identifier.
	key string
	// transcript is the file of the answer: each agent and subagent has its own.
	transcript string
	model      string
	// effort is empty when the model has none, or in an older transcript.
	effort string
	speed  string
	// continues is set when the answer called a tool: the turn goes on.
	continues bool
	usage     Tokens
	// longCacheWrites counts the tokens written to the cache for an hour.
	longCacheWrites int64
	// cost is the price of the answer through the API, in dollars.
	cost   float64
	priced bool
	// conversation is the session of Claude Code the answer belongs to, and
	// folder the one it worked in.
	conversation string
	folder       string
	// tools are the tools whose results the answer read, one per call; none
	// when it answered a message of the user.
	tools []string
}

// transcriptReading gathers the answers of several transcripts, each answer
// once, and the title of each conversation.
type transcriptReading struct {
	since   time.Time
	seen    map[string]bool
	answers []answer
	// rebuilds are the answers that paid again for a conversation cached before.
	rebuilds []cacheRebuild
	// titles holds the title of each conversation, the one the user gave
	// before the one Claude Code wrote.
	titles map[string]conversationTitle
}

type conversationTitle struct {
	text   string
	custom bool
}

func newTranscriptReading(since time.Time) *transcriptReading {
	return &transcriptReading{since: since, seen: map[string]bool{}, answers: []answer{}, titles: map[string]conversationTitle{}}
}

// readAnswers reads the transcripts changed since a moment and returns the
// answers given since then, oldest first, those of the subagents included. An
// answer written on several lines counts once.
func readAnswers(projectsDirectory string, since time.Time) []answer {
	return readTranscripts(projectsDirectory, since).answers
}

func readTranscripts(projectsDirectory string, since time.Time) *transcriptReading {
	reading := newTranscriptReading(since)
	files, _ := filepath.Glob(filepath.Join(projectsDirectory, "*", "*.jsonl"))
	subagentFiles, _ := filepath.Glob(filepath.Join(projectsDirectory, "*", "*", "subagents", "*.jsonl"))
	files = append(files, subagentFiles...)
	for _, file := range files {
		if info, err := os.Stat(file); err != nil || info.ModTime().Before(since) {
			continue
		}
		reading.read(file)
	}
	sortAnswers(reading.answers)
	return reading
}

// sortAnswers puts the oldest answers first.
func sortAnswers(answers []answer) {
	sort.SliceStable(answers, func(left, right int) bool { return answers[left].at.Before(answers[right].at) })
}

// mentionsTools tells, cheaply, whether a line may call a tool, carry a
// message of the user or name the conversation: the other lines without
// usage are skipped.
func mentionsTools(line string) bool {
	return strings.Contains(line, `"tool_use"`) || strings.Contains(line, `"type":"user"`) || strings.Contains(line, `Title"`)
}

func (reading *transcriptReading) read(file string) {
	handle, err := os.Open(file)
	if err != nil {
		return
	}
	defer func() { _ = handle.Close() }()
	scanner := bufio.NewScanner(handle)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumTranscriptLine)
	// toolNames names each call of a tool; pending are the tools whose
	// results the next answer reads.
	toolNames := map[string]string{}
	var pending []string
	follower := cacheFollower{}
	latestKey := ""
	for scanner.Scan() {
		line := scanner.Bytes()
		text := string(line)
		hasUsage := strings.Contains(text, `"usage"`)
		if !hasUsage && !mentionsTools(text) {
			continue
		}
		var entry transcriptEntry
		if json.Unmarshal(line, &entry) != nil {
			continue
		}
		switch entry.Type {
		case "ai-title", "custom-title":
			reading.recordTitle(entry)
			continue
		case "user":
			pending = pendingAfter(pending, entry, toolNames)
			continue
		case "assistant":
		default:
			continue
		}
		for _, block := range blocksOf(entry.Message.Content) {
			if block.Type == "tool_use" && block.ID != "" {
				toolNames[block.ID] = block.Name
			}
		}
		if !hasUsage {
			continue
		}
		each := answerOf(entry, file)
		key := entry.Message.ID + ":" + entry.RequestID
		// The cache is followed from the start of the transcript: the answer
		// before a rebuild is often of an earlier day.
		rebuild, rebuilt := cacheRebuild{}, false
		if entry.Message.ID == "" || key != latestKey {
			rebuild, rebuilt = follower.follow(each)
		}
		latestKey = key
		if entry.Message.ID != "" {
			each.key = key
		}
		if entry.Timestamp.Before(reading.since) || entry.Message.ID != "" && reading.seen[key] {
			continue
		}
		reading.seen[key] = true
		if rebuilt {
			reading.rebuilds = append(reading.rebuilds, rebuild)
		}
		each.tools = pending
		reading.answers = append(reading.answers, each)
		pending = nil
	}
}

// answerOf reads the usage of an answer of a transcript.
func answerOf(entry transcriptEntry, file string) answer {
	usage := entry.Message.Usage
	tokens := Tokens{
		Input:         usage.InputTokens,
		Output:        usage.OutputTokens,
		CacheCreation: usage.CacheCreationTokens,
		CacheRead:     usage.CacheReadTokens,
	}
	cost, priced := costOf(entry.Message.Model, usage.Speed, tokens, usage.CacheCreation.LongTokens)
	return answer{
		at:              entry.Timestamp,
		transcript:      file,
		model:           entry.Message.Model,
		effort:          entry.Effort,
		speed:           usage.Speed,
		continues:       entry.Message.StopReason == toolUseStopReason,
		usage:           tokens,
		longCacheWrites: usage.CacheCreation.LongTokens,
		cost:            cost,
		priced:          priced,
		conversation:    entry.SessionID,
		folder:          entry.Folder,
	}
}

func (reading *transcriptReading) recordTitle(entry transcriptEntry) {
	if entry.SessionID == "" {
		return
	}
	title := conversationTitle{text: strings.TrimSpace(entry.AITitle)}
	if custom := strings.TrimSpace(entry.CustomTitle); custom != "" {
		title = conversationTitle{text: custom, custom: true}
	}
	if title.text == "" || reading.titles[entry.SessionID].custom && !title.custom {
		return
	}
	reading.titles[entry.SessionID] = title
}

// pendingAfter adds the tools whose results a message of the user carries;
// a message the user wrote starts over, the next answer answering it.
func pendingAfter(pending []string, entry transcriptEntry, toolNames map[string]string) []string {
	blocks := blocksOf(entry.Message.Content)
	results := 0
	for _, block := range blocks {
		if block.Type == "tool_result" {
			results++
			pending = append(pending, toolNames[block.ToolUseID])
		}
	}
	if results == 0 && !entry.IsMeta && len(entry.Message.Content) > 0 {
		return nil
	}
	return pending
}

// blocksOf reads the blocks of a message; a message of text alone has none.
func blocksOf(content json.RawMessage) []contentBlock {
	if len(content) == 0 || content[0] != '[' {
		return nil
	}
	var blocks []contentBlock
	_ = json.Unmarshal(content, &blocks)
	return blocks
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
	// answers come oldest first.
	answers []answer
	// dollarsPerPercent is what one percent of the limit costs at the API
	// prices; zero while unknown.
	dollarsPerPercent float64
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
	reading := newTranscriptReading(time.Time{})
	for _, file := range files {
		reading.read(file)
	}
	return tokensSince(reading.answers, time.Time{}), tokensSince(reading.answers, since)
}
