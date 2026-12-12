package claudecode

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoteSessionURL(t *testing.T) {
	const active = `{"sessionId":"s1","bridgeSessionId":"session_abc","updatedAt":2}`
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"remote control on", map[string]string{"1.json": active}, "https://claude.ai/code/session_abc"},
		{"never switched on", map[string]string{"1.json": `{"sessionId":"s1","updatedAt":2}`}, ""},
		{"switched off", map[string]string{"1.json": `{"sessionId":"s1","bridgeSessionId":null,"updatedAt":2}`}, ""},
		{"another session", map[string]string{"1.json": `{"sessionId":"s2","bridgeSessionId":"session_abc"}`}, ""},
		{"file left by a crash", map[string]string{"1.json": active, "2.json": `{"sessionId":"s1","updatedAt":3}`}, ""},
		{"unreadable file beside it", map[string]string{"1.json": active, "2.json": `{"sess`}, "https://claude.ai/code/session_abc"},
		{"no session", nil, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			directory := t.TempDir()
			for name, content := range testCase.files {
				if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			provider := &Provider{sessionsDirectory: directory}
			if got := provider.RemoteSessionURL("s1"); got != testCase.want {
				t.Fatalf("RemoteSessionURL = %q, want %q", got, testCase.want)
			}
		})
	}
}
