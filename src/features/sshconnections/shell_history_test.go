package sshconnections

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSSHCommandsOfAHistory(t *testing.T) {
	cases := []struct {
		name     string
		history  string
		expected []string
	}{
		{"zsh with times", ": 1700000000:0;ssh first\n: 1700000001:5;ls\n: 1700000002:0;ssh -p 22 second\n", []string{"ssh -p 22 second", "ssh first"}},
		{"bash with times", "#1700000000\nssh first\n#1700000001\nexport TOKEN=secret\n", []string{"ssh first"}},
		{"fish", "- cmd: ssh first\n  when: 1700000000\n- cmd: ssh-keygen\n  when: 1700000001\n", []string{"ssh first"}},
		{"other line endings", "ssh first\r\nsshfs host:\r\n", []string{"ssh first"}},
		{"empty", "", []string{}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if actual := sshCommandsOf(testCase.history); !slices.Equal(actual, testCase.expected) {
				t.Fatalf("commands = %q, want %q", actual, testCase.expected)
			}
		})
	}
}

func TestShellHistoryFilesListsTheConfiguredOneOnce(t *testing.T) {
	home := t.TempDir()
	zsh := filepath.Join(home, ".zsh_history")
	files := shellHistoryFiles(home, func(name string) string {
		return map[string]string{"HISTFILE": zsh}[name]
	})
	if files[0] != zsh || slices.Contains(files[1:], zsh) {
		t.Fatalf("files = %q, want %s first and once", files, zsh)
	}
}

func TestReadEndKeepsTheLatestCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history")
	if err := os.WriteFile(path, []byte("ssh first\nssh second\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if content, err := readEnd(path, 11); err != nil || content != "ssh second\n" {
		t.Fatalf("content = %q, %v", content, err)
	}
}
