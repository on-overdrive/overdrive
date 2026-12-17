package usage

import (
	"path/filepath"
	"sort"
	"time"
)

// consumerSpans are the recent work the conversations responsible for the
// pace of a window are read from: twice the half life of its recent pace.
var consumerSpans = map[string]time.Duration{
	WindowFiveHour: time.Hour,
	WindowSevenDay: 6 * time.Hour,
}

const (
	// leastConsumerShare is the smallest part of the recent spending that
	// makes a conversation worth naming.
	leastConsumerShare = 0.1
	// mostConsumers bounds the conversations named.
	mostConsumers = 3
)

// Consumer is a conversation of Claude Code and what it used of a window
// lately, its subagents included.
type Consumer struct {
	// Conversation is the session of Claude Code.
	Conversation string `json:"conversation"`
	// Title is the title of the conversation, or the name of its folder.
	Title string `json:"title"`
	// Project is the project of its task, or the name of its folder.
	Project string `json:"project"`
	// Folder is where the conversation worked.
	Folder string `json:"folder"`
	// Share is its part of what every conversation spent lately, from 0 to 1.
	Share float64 `json:"share"`
	// PercentagePerHour is the share of the limit it used per hour lately;
	// zero while the price of a percent is unknown.
	PercentagePerHour float64 `json:"percentagePerHour"`
	// TaskID and TerminalID are where Overdrive runs it; empty for a
	// conversation held outside Overdrive.
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
}

// consumersOf names the conversations that spent the most between two
// moments, each with at least a tenth of the spending, the largest first.
func consumersOf(answers []answer, titles map[string]conversationTitle, from time.Time, to time.Time, dollarsPerPercent float64) []Consumer {
	spent := map[string]float64{}
	folders := map[string]string{}
	total := 0.0
	for position := answersUntil(answers, from); position < len(answers) && !answers[position].at.After(to); position++ {
		each := answers[position]
		if each.conversation == "" || each.cost <= 0 {
			continue
		}
		spent[each.conversation] += each.cost
		folders[each.conversation] = each.folder
		total += each.cost
	}
	consumers := []Consumer{}
	if total <= 0 {
		return consumers
	}
	hours := to.Sub(from).Hours()
	for conversation, cost := range spent {
		share := cost / total
		if share < leastConsumerShare {
			continue
		}
		consumer := Consumer{Conversation: conversation, Folder: folders[conversation], Share: share}
		consumer.Title = titles[conversation].text
		consumer.Project = filepath.Base(consumer.Folder)
		if consumer.Title == "" {
			consumer.Title = consumer.Project
		}
		if dollarsPerPercent > 0 && hours > 0 {
			consumer.PercentagePerHour = cost / dollarsPerPercent / hours
		}
		consumers = append(consumers, consumer)
	}
	sort.Slice(consumers, func(first int, second int) bool {
		if consumers[first].Share != consumers[second].Share {
			return consumers[first].Share > consumers[second].Share
		}
		return consumers[first].Conversation < consumers[second].Conversation
	})
	if len(consumers) > mostConsumers {
		consumers = consumers[:mostConsumers]
	}
	return consumers
}
