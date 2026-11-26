package app

import (
	"os"

	"github.com/overdrive-app/overdrive/src/features/notifications"
)

// RunHook implements `overdrive hook <event> [payload]`, called by agent
// hooks. It never fails loudly: a hook error must not disturb the agent.
func RunHook(arguments []string) {
	if len(arguments) == 0 {
		return
	}
	_ = notifications.SendHookReport(arguments[0], arguments[1:], os.Stdin)
}
