package oneshot

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func TestRunAddsItsEnvironmentOverThatOfTheApplication(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a Unix shell")
	}
	t.Setenv("ONE_SHOT_ACCOUNT", "home")
	command := Command{
		AgentName:   "Shell",
		Arguments:   []string{"sh", "-c", `printf %s "$ONE_SHOT_ACCOUNT"`},
		Environment: map[string]string{"ONE_SHOT_ACCOUNT": "work"},
	}
	reply, err := Run(context.Background(), command, t.TempDir(), "", 10*time.Second)
	if err != nil || reply != "work" {
		t.Fatalf("reply = %q, %v", reply, err)
	}
}
