package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrustFolderKeepsTheRestOfTheConfiguration(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", directory)
	path := filepath.Join(directory, ".claude.json")
	original := `{"numStartups": 12, "userID": 9007199254740993123, "projects": {"/work": {"allowedTools": ["Bash"]}}}`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := TrustFolder("/bots/atlas"); err != nil {
		t.Fatal(err)
	}
	if err := TrustFolder("/bots/atlas"); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(path)
	if !strings.Contains(string(content), "9007199254740993123") {
		t.Fatalf("a number changed:\n%s", content)
	}
	var configuration struct {
		NumStartups int `json:"numStartups"`
		Projects    map[string]struct {
			AllowedTools           []string `json:"allowedTools"`
			HasTrustDialogAccepted bool     `json:"hasTrustDialogAccepted"`
		} `json:"projects"`
	}
	if err := json.Unmarshal(content, &configuration); err != nil {
		t.Fatal(err)
	}
	if configuration.NumStartups != 12 || len(configuration.Projects["/work"].AllowedTools) != 1 ||
		configuration.Projects["/work"].HasTrustDialogAccepted || !configuration.Projects["/bots/atlas"].HasTrustDialogAccepted {
		t.Fatalf("configuration = %+v", configuration)
	}
}

func TestTrustFolderNamesTheFolderAsClaudeCodeDoes(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", directory)
	if err := TrustFolder(filepath.FromSlash("C:/bots/atlas")); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(directory, ".claude.json"))
	if err != nil || !strings.Contains(string(content), `"C:/bots/atlas"`) {
		t.Fatalf("content = %s, %v", content, err)
	}
}

func TestTrustFolderCreatesTheConfiguration(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", directory)
	if err := TrustFolder("/bots/atlas"); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(directory, ".claude.json"))
	if err != nil || !strings.Contains(string(content), `"hasTrustDialogAccepted": true`) {
		t.Fatalf("content = %s, %v", content, err)
	}
}

func TestTrustFolderReachesEveryAccount(t *testing.T) {
	home, missing, work := t.TempDir(), filepath.Join(t.TempDir(), "missing"), t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	if err := TrustFolder("/bots/atlas", missing, work); err == nil {
		t.Fatal("the account whose folder is missing went unnoticed")
	}
	for _, directory := range []string{home, work} {
		content, err := os.ReadFile(filepath.Join(directory, ".claude.json"))
		if err != nil || !strings.Contains(string(content), `"/bots/atlas"`) {
			t.Fatalf("%s: content = %s, %v", directory, content, err)
		}
	}
}
