package usage

import (
	"path/filepath"
	"time"
)

// conversationCosts adds up what conversations cost, reading only what
// was added to their transcripts. One goroutine uses it at a time.
type conversationCosts struct {
	projectsDirectory string
	known             map[string]*transcriptLog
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
	log, found := costs.known[file]
	if !found {
		log = newTranscriptLog(file)
		if costs.known == nil {
			costs.known = map[string]*transcriptLog{}
		}
		costs.known[file] = log
	}
	log.refresh()
	reading := newTranscriptReading(time.Time{})
	reading.add(log)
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
