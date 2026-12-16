package usage

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	// UserMessagesKey stands, among the tools, for the answers to a message
	// of the user rather than to the result of a tool.
	UserMessagesKey = ""
	// overdriveWorktreesSuffix ends the folder Overdrive keeps the worktrees
	// of a repository in, beside it.
	overdriveWorktreesSuffix = ".worktrees"
)

var (
	// claudeWorktreesFolder is where Claude Code keeps its own worktrees,
	// inside the repository.
	claudeWorktreesFolder = string(filepath.Separator) + filepath.Join(".claude", "worktrees") + string(filepath.Separator)
	// gitWorktreesFolder is where git keeps what it knows of each linked
	// worktree, inside the .git folder of the main one.
	gitWorktreesFolder = string(filepath.Separator) + filepath.Join(".git", "worktrees") + string(filepath.Separator)
)

// DayShare counts the tokens one project, conversation or tool used on one
// day, with every model.
type DayShare struct {
	// Day is the local date, as 2006-01-02.
	Day string `json:"day"`
	// Key is the folder of the repository of a project, the identifier of a
	// conversation, or the name of a tool.
	Key     string  `json:"key"`
	Total   int64   `json:"total"`
	APICost float64 `json:"apiCost"`
	// Calls counts the results of a tool the answers read; zero otherwise.
	Calls int64 `json:"calls,omitempty"`
}

// ConversationLabel tells what a conversation of Claude Code was about.
type ConversationLabel struct {
	Title string `json:"title"`
	// Project is the folder of the repository the conversation worked in.
	Project string `json:"project"`
	// TaskID is the task of Overdrive that held it, and Work what started it;
	// empty for a conversation held outside Overdrive.
	TaskID string           `json:"taskId,omitempty"`
	Work   domain.AgentWork `json:"work,omitempty"`
}

// breakdown adds up the answers by local day and project, conversation and
// tool. An answer reading the results of several tools is shared evenly
// between them, so that the tools add up to the answers.
type breakdown struct {
	projects      []DayShare
	conversations []DayShare
	tools         []DayShare
	labels        map[string]ConversationLabel
}

func breakdownOf(reading *transcriptReading) breakdown {
	projects := newShareCounter()
	conversations := newShareCounter()
	tools := newShareCounter()
	labels := map[string]ConversationLabel{}
	resolver := projectResolver{known: map[string]string{}}
	for _, each := range reading.answers {
		day := each.at.Local().Format(dayLayout)
		total := each.usage.Input + each.usage.Output + each.usage.CacheCreation + each.usage.CacheRead
		cost := 0.0
		if each.priced {
			cost = each.cost
		}
		project := resolver.projectOf(each.folder)
		if project != "" {
			projects.add(day, project, total, cost, 0)
		}
		if each.conversation != "" {
			conversations.add(day, each.conversation, total, cost, 0)
			label := labels[each.conversation]
			if label.Project == "" {
				label.Project = project
			}
			labels[each.conversation] = label
		}
		if len(each.tools) == 0 {
			tools.add(day, UserMessagesKey, total, cost, 0)
			continue
		}
		parts := int64(len(each.tools))
		for position, tool := range each.tools {
			share := total / parts
			// The first tool takes the remainder, so the shares add up.
			if position == 0 {
				share += total % parts
			}
			tools.add(day, tool, share, cost/float64(parts), 1)
		}
	}
	for conversation, title := range reading.titles {
		if label, found := labels[conversation]; found {
			label.Title = title.text
			labels[conversation] = label
		}
	}
	return breakdown{projects: projects.shares(), conversations: conversations.shares(), tools: tools.shares(), labels: labels}
}

type shareCounter struct {
	byKey map[string]*DayShare
	keys  []string
}

func newShareCounter() *shareCounter {
	return &shareCounter{byKey: map[string]*DayShare{}}
}

func (counter *shareCounter) add(day string, key string, total int64, cost float64, calls int64) {
	composite := day + "\x00" + key
	share, found := counter.byKey[composite]
	if !found {
		share = &DayShare{Day: day, Key: key}
		counter.byKey[composite] = share
		counter.keys = append(counter.keys, composite)
	}
	share.Total += total
	share.APICost += cost
	share.Calls += calls
}

func (counter *shareCounter) shares() []DayShare {
	shares := make([]DayShare, 0, len(counter.keys))
	for _, key := range counter.keys {
		shares = append(shares, *counter.byKey[key])
	}
	return shares
}

// mergeShares keeps, for each day and key, the larger count, as mergeDays
// does for the models.
func mergeShares(known []DayShare, read []DayShare) []DayShare {
	index := map[string]int{}
	merged := append([]DayShare{}, known...)
	for position, share := range merged {
		index[share.Day+"\x00"+share.Key] = position
	}
	for _, share := range read {
		key := share.Day + "\x00" + share.Key
		if position, found := index[key]; found {
			if share.Total > merged[position].Total {
				merged[position] = share
			}
			continue
		}
		index[key] = len(merged)
		merged = append(merged, share)
	}
	sort.Slice(merged, func(first int, second int) bool {
		if merged[first].Day != merged[second].Day {
			return merged[first].Day < merged[second].Day
		}
		return merged[first].Key < merged[second].Key
	})
	return merged
}

// mergeLabels keeps the label of every conversation, the latest title first.
func mergeLabels(known map[string]ConversationLabel, read map[string]ConversationLabel) map[string]ConversationLabel {
	merged := make(map[string]ConversationLabel, len(known)+len(read))
	for conversation, label := range known {
		merged[conversation] = label
	}
	for conversation, label := range read {
		previous := merged[conversation]
		if label.Title == "" {
			label.Title = previous.Title
		}
		if label.Project == "" {
			label.Project = previous.Project
		}
		merged[conversation] = label
	}
	return merged
}

// projectResolver finds the repository a folder belongs to, so that the
// worktrees of a repository count for one project.
type projectResolver struct {
	known map[string]string
}

func (resolver projectResolver) projectOf(folder string) string {
	if folder == "" {
		return ""
	}
	if project, found := resolver.known[folder]; found {
		return project
	}
	project := repositoryOf(folder)
	resolver.known[folder] = project
	return project
}

// repositoryOf is the main worktree of the repository holding a folder. A
// folder gone, as a removed worktree is, is told by where Overdrive and
// Claude Code put their worktrees; a folder outside any repository is its
// own project.
func repositoryOf(folder string) string {
	folder = filepath.Clean(folder)
	for directory := folder; ; directory = filepath.Dir(directory) {
		gitPath := filepath.Join(directory, ".git")
		if info, err := os.Stat(gitPath); err == nil {
			if info.IsDir() {
				return directory
			}
			if main, found := mainWorktreeOf(gitPath); found {
				return main
			}
			return directory
		}
		if filepath.Dir(directory) == directory {
			break
		}
	}
	if position := strings.Index(folder, claudeWorktreesFolder); position > 0 {
		return folder[:position]
	}
	for directory := folder; filepath.Dir(directory) != directory; directory = filepath.Dir(directory) {
		if strings.HasSuffix(directory, overdriveWorktreesSuffix) && len(filepath.Base(directory)) > len(overdriveWorktreesSuffix) {
			return strings.TrimSuffix(directory, overdriveWorktreesSuffix)
		}
	}
	return folder
}

// mainWorktreeOf reads the .git file of a linked worktree, which points into
// the .git folder of the main one.
func mainWorktreeOf(gitFile string) (string, bool) {
	content, err := os.ReadFile(gitFile)
	if err != nil {
		return "", false
	}
	gitDirectory, found := strings.CutPrefix(strings.TrimSpace(string(content)), "gitdir:")
	if !found {
		return "", false
	}
	gitDirectory = filepath.Clean(strings.TrimSpace(gitDirectory))
	if !filepath.IsAbs(gitDirectory) {
		gitDirectory = filepath.Join(filepath.Dir(gitFile), gitDirectory)
	}
	position := strings.Index(gitDirectory+string(filepath.Separator), gitWorktreesFolder)
	if position <= 0 {
		return "", false
	}
	return gitDirectory[:position], true
}
