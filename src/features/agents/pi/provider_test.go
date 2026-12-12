package pi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

func TestLaunchChoosesTheSessionAndLoadsTheExtension(t *testing.T) {
	contextFile := filepath.Join(t.TempDir(), "context.md")
	if err := os.WriteFile(contextFile, []byte("Be careful."), 0o644); err != nil {
		t.Fatal(err)
	}
	launch, err := New().Launch(agents.LaunchRequest{
		WorkingDirectory: "/work",
		HookExecutable:   "/opt/over drive",
		ContextFile:      contextFile,
		ExtraArguments:   []string{"--model", "sonnet"},
		Prompt:           "-fix the login",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"pi", "--session-id", launch.SessionIdentifier,
		"--extension", filepath.Join("/work", ExtensionRelativePath),
		"--append-system-prompt", contextFile,
		"--model", "sonnet",
		"--", "-fix the login",
	}
	if launch.SessionIdentifier == "" || strings.Join(launch.Arguments, "|") != strings.Join(want, "|") {
		t.Fatalf("arguments = %q, want %q", launch.Arguments, want)
	}
	if len(launch.Files) != 1 || launch.Files[0].Path != filepath.Join("/work", ExtensionRelativePath) {
		t.Fatalf("files = %+v", launch.Files)
	}
	for _, expected := range []string{`"/opt/over drive"`, "export default function (pi)", `pi.on("agent_end"`, `"` + agents.HookEventTurnCompleted + `"`} {
		if !strings.Contains(launch.Files[0].Content, expected) {
			t.Errorf("the extension lacks %s:\n%s", expected, launch.Files[0].Content)
		}
	}
}

func TestLaunchWithoutHooksOrContextPassesNothingExtra(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{WorkingDirectory: "/work", ContextFile: "/missing/context.md"})
	if len(launch.Arguments) != 3 || len(launch.Files) != 0 {
		t.Fatalf("launch = %+v", launch)
	}
}

func TestResume(t *testing.T) {
	cases := map[string]struct {
		session string
		prompt  string
		want    string
	}{
		"a known session":        {session: "0b5c", want: "pi --session-id 0b5c"},
		"with a message":         {session: "0b5c", prompt: "go on", want: "pi --session-id 0b5c -- go on"},
		"the last of the folder": {session: "", want: "pi --continue"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			resumed, err := New().Resume(agents.LaunchRequest{Prompt: testCase.prompt}, testCase.session)
			if err != nil || strings.Join(resumed.Arguments, " ") != testCase.want || resumed.SessionIdentifier != testCase.session {
				t.Fatalf("resume = %+v, %v, want %q", resumed, err, testCase.want)
			}
		})
	}
}
