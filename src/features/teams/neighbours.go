package teams

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// maximumRequestLength bounds what is quoted of the request of a neighbour,
// which `task read` shows whole.
const maximumRequestLength = 400

// The chat recognises these words: see relayed-message.ts.
const neighbourHeader = "A message from Overdrive about the agents sharing your folder, not from the user:\n\n"

const neighbourAdvice = `Go on with your own work, and work together:

- Its changes show next to yours in git: leave them alone, and never undo them. Commit your own files only, by path (` + "`git commit -- <files>`" + `), without ` + "`git add -A`, `git stash`, `git reset --hard` or a change of branch" + `.
- Write to it before you change a file it is changing, and when what you did changes its work, such as a renamed function or files generated again. Keep it short, and do not wait for an answer you can do without.
- Tell the user in one line when you change your plan because of it.

No need to answer this message.`

// observeNeighbours looks, once the agent had time to save what it was asked,
// for others at work in the same folder. It returns at once.
func (coordinator *Coordinator) observeNeighbours(taskID string) {
	time.AfterFunc(coordinator.reportDelay, func() {
		coordinator.mutex.Lock()
		coordinator.shared[taskID] = true
		coordinator.mutex.Unlock()
		coordinator.wake()
	})
}

// introduce tells the agents at work in a same folder about each other. One
// that cannot take the message yet hears it later, if both still work: it is
// never woken for it.
func (coordinator *Coordinator) introduce() {
	coordinator.mutex.Lock()
	taskIDs := make([]string, 0, len(coordinator.shared))
	for taskID := range coordinator.shared {
		taskIDs = append(taskIDs, taskID)
	}
	clear(coordinator.shared)
	coordinator.mutex.Unlock()

	for _, taskID := range taskIDs {
		settled, err := coordinator.introduceIn(taskID)
		if err != nil {
			slog.Warn("telling the agents of a folder about each other", "task", taskID, "error", err)
		}
		if !settled {
			coordinator.mutex.Lock()
			coordinator.shared[taskID] = true
			coordinator.mutex.Unlock()
		}
	}
}

// introduceIn reports whether nobody is left to tell in the folder of a task.
func (coordinator *Coordinator) introduceIn(taskID string) (bool, error) {
	task, err := coordinator.tasks.Find(taskID)
	if failures.Is(err, failures.KindNotFound) {
		return true, nil
	}
	// The conversations of a bot, in a folder outside git, are one agent.
	if err != nil || task.Branch == "" {
		return true, err
	}
	working, err := coordinator.agents.WorkingIn(task)
	if err != nil || len(working) < 2 {
		return true, err
	}
	requests := make([]SaidMessage, len(working))
	for index, agent := range working {
		requests[index] = coordinator.agents.LastRequest(agent.Recipient)
	}
	settled := true
	for reader, agent := range working {
		if !coordinator.agents.CanBeTold(agent.Recipient) {
			continue
		}
		news := map[string]string{}
		var texts, terminalIDs []string
		for other, neighbour := range working {
			key := agent.Recipient.TerminalID + " " + agent.SessionID + " " + neighbour.Recipient.TerminalID
			request := requests[other].Time + " " + requests[other].Text
			if told, known := coordinator.introduced[key]; other == reader || known && told == request {
				continue
			}
			news[key] = request
			texts = append(texts, describeNeighbour(neighbour, requests[other].Text))
			terminalIDs = append(terminalIDs, neighbour.Recipient.TerminalID)
		}
		if len(texts) == 0 {
			continue
		}
		delivered, err := coordinator.agents.Tell(agent.Recipient, neighbourHeader+strings.Join(texts, "\n\n")+"\n\n"+neighbourAdvice)
		if err != nil {
			return false, err
		}
		if !delivered {
			settled = false
			continue
		}
		for key, request := range news {
			coordinator.introduced[key] = request
		}
		coordinator.publisher.Publish(domain.EventAgentsIntroduced, domain.AgentsIntroducedEvent{
			TaskID: taskID, TerminalID: agent.Recipient.TerminalID, NeighbourTerminalIDs: terminalIDs,
		})
	}
	return settled, nil
}

func describeNeighbour(neighbour WorkingAgent, request string) string {
	text := fmt.Sprintf("Another agent, %s, works in this folder at the same time as you, on the same branch.", neighbour.Name)
	if request = strings.Join(strings.Fields(request), " "); request != "" {
		text += " The user asked it, not you: “" + clipped(request, maximumRequestLength) + "”"
	}
	return text + fmt.Sprintf("\n\nRead what it did, or write to it:\n\n"+
		"```sh\n\"$OVERDRIVE_CLI\" task read %[1]s --terminal %[2]s\n\"$OVERDRIVE_CLI\" task send %[1]s --terminal %[2]s --message \"...\"\n```",
		neighbour.Recipient.TaskID, neighbour.Recipient.TerminalID)
}
