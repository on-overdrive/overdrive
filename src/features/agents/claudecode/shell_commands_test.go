package claudecode

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestEvaluatedCommand(t *testing.T) {
	const load = "source /home/me/.claude/shell-snapshots/snapshot-zsh-a.sh 2>/dev/null || true && eval "
	const end = " < /dev/null && pwd -P >| /tmp/claude-1-cwd"
	for _, test := range []struct {
		name, script, want string
	}{
		{"plain", load + "' bash /tmp/snap.sh'" + end, "bash /tmp/snap.sh"},
		{"with quotes", load + `'git commit -m '"'"'a "b" \n'"'"''` + end, `git commit -m 'a "b" \n'`},
		{"between double quotes", load + `"echo 'a' \"b\" \$HOME \n"` + end, `echo 'a' "b" $HOME \n`},
		{"several lines", load + "'echo a\necho b'" + end, "echo a\necho b"},
		{"another process", "eval 'npm start'", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := evaluatedCommand([]string{"/bin/zsh", "-c", test.script}); got != test.want {
				t.Errorf("evaluatedCommand() = %q, want %q", got, test.want)
			}
		})
	}
	if got := evaluatedCommand(nil); got != "" {
		t.Errorf("evaluatedCommand(nil) = %q", got)
	}
}

func TestRunningShellCommandsReadsTheProcessesOfTheSession(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not tell the command line of a process")
	}
	if _, err := exec.LookPath("pgrep"); err != nil {
		t.Skip("pgrep is missing")
	}
	directory := t.TempDir()
	session := fmt.Sprintf(`{"sessionId":"s1","pid":%d,"updatedAt":1}`, os.Getpid())
	if err := os.WriteFile(filepath.Join(directory, "1.json"), []byte(session), 0o600); err != nil {
		t.Fatal(err)
	}
	provider := &Provider{sessionsDirectory: directory}

	shell := exec.Command("/bin/sh", "-c", "true /shell-snapshots/a.sh && eval 'read -r answer' && true")
	input, err := shell.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := shell.Start(); err != nil {
		t.Fatal(err)
	}
	var commands []string
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline) && len(commands) == 0; {
		commands = provider.RunningShellCommands("s1")
	}
	_ = input.Close()
	_ = shell.Wait()
	if !slices.Equal(commands, []string{"read -r answer"}) {
		t.Fatalf("commands = %q", commands)
	}
	if commands := provider.RunningShellCommands("s1"); len(commands) != 0 {
		t.Fatalf("commands = %q once it ended", commands)
	}
	if commands := provider.RunningShellCommands("another"); len(commands) != 0 {
		t.Fatalf("commands = %q of another session", commands)
	}
}
