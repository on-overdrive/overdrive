//go:build windows

package conversations

import "github.com/overdrive-app/overdrive/src/shared/failures"

// stopWritersOf fails: Windows does not tell which process prints to a file
// apart from the agent, which must not end with it.
func stopWritersOf(string) error {
	return failures.New(failures.KindInvalidInput, "Overdrive cannot stop a background shell on Windows: ask the agent to stop it")
}
