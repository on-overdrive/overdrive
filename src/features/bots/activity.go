package bots

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	activityFileName = "activity.jsonl"
	// maximumActivityDetail bounds what an entry keeps of a command or a
	// message.
	maximumActivityDetail = 1200
	// maximumActivities bounds what Activity returns.
	maximumActivities = 300
)

// Kinds of activity.
const (
	// ActivityCommand is a command of Overdrive the bot ran.
	ActivityCommand = "command"
	// ActivityMessage is a message another bot or agent sent the bot.
	ActivityMessage = "message"
	// ActivitySchedule is a scheduled task that woke the bot.
	ActivitySchedule = "schedule"
	// ActivityEvent is an event of Overdrive or of the computer the bot
	// reacted to.
	ActivityEvent = "event"
	// ActivityConversation is a conversation the user deleted.
	ActivityConversation = "conversation"
)

// Activity is something the bot did, or that happened to it. Its folder keeps
// them all, one per line of activity.jsonl.
type Activity struct {
	At   time.Time `json:"at"`
	Kind string    `json:"kind"`
	// Action names what happened, such as "schedule create" for a command.
	Action string `json:"action"`
	Detail string `json:"detail"`
	Failed bool   `json:"failed"`
	Error  string `json:"error,omitempty"`
	// TerminalID is the conversation the bot did it in, when known.
	TerminalID string `json:"terminalId,omitempty"`
	// ScheduleID is the scheduled task it created, which goes away with
	// the conversation.
	ScheduleID string `json:"scheduleId,omitempty"`
}

// Activity returns what a bot did and what happened to it, the newest first.
func (service *Service) Activity(botID string) ([]Activity, error) {
	file, err := os.Open(filepath.Join(service.store.folderOf(botID), activityFileName))
	if errors.Is(err, os.ErrNotExist) {
		return []Activity{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the activity of the bot: %w", err)
	}
	defer func() { _ = file.Close() }()
	activities := []Activity{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		var activity Activity
		if json.Unmarshal(scanner.Bytes(), &activity) == nil {
			activities = append(activities, activity)
		}
	}
	if len(activities) > maximumActivities {
		activities = activities[len(activities)-maximumActivities:]
	}
	for left, right := 0, len(activities)-1; left < right; left, right = left+1, right-1 {
		activities[left], activities[right] = activities[right], activities[left]
	}
	return activities, scanner.Err()
}

// Record keeps something the bot did, or that happened to it, and tells the
// interface.
func Record(service *Service, botID string, activity Activity) error {
	if activity.At.IsZero() {
		activity.At = time.Now()
	}
	activity.Detail = clipped(activity.Detail)
	line, err := json.Marshal(activity)
	if err != nil {
		return err
	}
	service.mutex.Lock()
	file, err := os.OpenFile(filepath.Join(service.store.folderOf(botID), activityFileName), os.O_APPEND|os.O_CREATE|os.O_WRONLY, fileMode)
	if err == nil {
		_, err = file.Write(append(line, '\n'))
		err = errors.Join(err, file.Close())
	}
	service.mutex.Unlock()
	if err != nil {
		return fmt.Errorf("keeping the activity of the bot: %w", err)
	}
	if service.publisher != nil {
		service.publisher.Publish(domain.EventBotActivity, domain.BotActivityEvent{BotID: botID})
	}
	return nil
}

func clipped(text string) string {
	text = strings.TrimSpace(text)
	if runes := []rune(text); len(runes) > maximumActivityDetail {
		return string(runes[:maximumActivityDetail]) + "…"
	}
	return text
}
