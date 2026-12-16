package app

import (
	"fmt"
	"os"
	"time"

	"github.com/overdrive-app/overdrive/src/features/notifications"
	"github.com/overdrive-app/overdrive/src/features/usage"
)

// RunHook implements `overdrive hook <event> [payload]`, called by agent
// hooks. It never fails loudly: a hook error must not disturb the agent.
// The status line event also prints the line Claude Code shows: the user's
// own status line when configured, otherwise a usage summary.
func RunHook(arguments []string) {
	if len(arguments) == 0 {
		return
	}
	event := arguments[0]
	payload := notifications.ReadHookPayload(arguments[1:], os.Stdin)
	if notifications.IsAnswerHook(event) {
		if output := notifications.AskHook(event, payload); output != nil {
			fmt.Println(string(output))
		}
		return
	}
	if output, err := notifications.SendHookReport(event, payload); err == nil && output != nil {
		fmt.Println(string(output))
		return
	}

	if event != notifications.HookEventStatusLine || payload == nil {
		return
	}
	if line, configured := usage.RunUserStatusLine(payload); configured {
		fmt.Println(line)
		return
	}
	if summary, err := usage.ParseStatusLine("", payload, timeNow()); err == nil {
		fmt.Println(usage.FormatStatusLine(summary))
	}
}

var timeNow = time.Now
