package usage

import (
	"os"
	"path/filepath"
	"time"
)

// transcriptStamp tells whether a transcript changed since it was read.
type transcriptStamp struct {
	modifiedAt time.Time
	size       int64
}

type transcriptCost struct {
	stamp   transcriptStamp
	answers []answer
}

// conversationCosts adds up what conversations cost, reading again only the
// transcripts that changed. One goroutine uses it at a time.
type conversationCosts struct {
	projectsDirectory string
	known             map[string]transcriptCost
}

// since is what conversations cost since a moment, at the API prices, the
// work of their subagents included.
func (costs *conversationCosts) since(conversations []string, from time.Time) float64 {
	total := 0.0
	seen := map[string]bool{}
	for _, conversation := range conversations {
		for _, file := range costs.transcriptsOf(conversation) {
			for _, each := range costs.answersOf(file) {
				// A forked conversation starts with the answers of the first one.
				if each.at.Before(from) || each.key != "" && seen[each.key] {
					continue
				}
				seen[each.key] = true
				total += each.cost
			}
		}
	}
	return total
}

func (costs *conversationCosts) transcriptsOf(conversation string) []string {
	if conversation == "" || costs.projectsDirectory == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(costs.projectsDirectory, "*", conversation+".jsonl"))
	subagents, _ := filepath.Glob(filepath.Join(costs.projectsDirectory, "*", conversation, "subagents", "*.jsonl"))
	return append(files, subagents...)
}

func (costs *conversationCosts) answersOf(file string) []answer {
	information, err := os.Stat(file)
	if err != nil {
		return nil
	}
	stamp := transcriptStamp{modifiedAt: information.ModTime(), size: information.Size()}
	if known, found := costs.known[file]; found && known.stamp == stamp {
		return known.answers
	}
	reading := newTranscriptReading(time.Time{})
	reading.read(file)
	if costs.known == nil {
		costs.known = map[string]transcriptCost{}
	}
	costs.known[file] = transcriptCost{stamp: stamp, answers: reading.answers}
	return reading.answers
}

// keepOnly forgets the transcripts of the other conversations.
func (costs *conversationCosts) keepOnly(conversations map[string]bool) {
	kept := map[string]bool{}
	for conversation := range conversations {
		for _, file := range costs.transcriptsOf(conversation) {
			kept[file] = true
		}
	}
	for file := range costs.known {
		if !kept[file] {
			delete(costs.known, file)
		}
	}
}
