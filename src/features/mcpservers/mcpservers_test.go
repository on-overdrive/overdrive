package mcpservers

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeServerVariable turns the test binary into an MCP server over stdio.
const fakeServerVariable = "OVERDRIVE_FAKE_MCP_SERVER"

func TestMain(main *testing.M) {
	if os.Getenv(fakeServerVariable) != "" {
		runFakeServer()
		return
	}
	os.Exit(main.Run())
}

// runFakeServer answers initialize and tools/list on its standard streams.
func runFakeServer() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var received struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.Unmarshal(scanner.Bytes(), &received)
		fmt.Println("a log line that is no message")
		switch received.Method {
		case "initialize":
			fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":"2025-06-18","capabilities":{}}}`+"\n", received.ID)
		case "tools/list":
			fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"read","description":"Reads"},{"name":"write","description":"Writes"}]}}`+"\n", received.ID)
		}
	}
}

type fakeSettings map[string]string

func (settings fakeSettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings fakeSettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

type fakeFiles []string

func (files fakeFiles) ConfigurationFiles() []string { return files }

func newService(files ...string) *Service {
	return NewService(fakeSettings{}, fakeFiles(files))
}

func stdioServer(name string) Server {
	return Server{Name: name, Transport: TransportStdio, Command: os.Args[0], Environment: map[string]string{fakeServerVariable: "1"}, Enabled: true}
}

func TestSaveAddsChangesAndChecksTheNames(t *testing.T) {
	service := newService()
	added, err := service.Save(Server{Name: " docs ", Transport: TransportHTTP, URL: "https://example.com/mcp", Enabled: true})
	if err != nil || added.ID == "" || added.Name != "docs" || added.Headers == nil {
		t.Fatalf("Save() = %+v, %v", added, err)
	}
	if _, err := service.Save(Server{Name: "DOCS", Transport: TransportStdio, Command: "npx"}); err == nil {
		t.Fatal("a second server took the same name")
	}
	added.Name = "documents"
	if _, err := service.Save(added); err != nil {
		t.Fatal(err)
	}
	if listed, _ := service.List(); len(listed) != 1 || listed[0].Name != "documents" {
		t.Fatalf("List() = %+v", listed)
	}
	if _, err := service.Save(Server{ID: "gone", Name: "other", Transport: TransportStdio, Command: "npx"}); err == nil {
		t.Fatal("a server that does not exist was changed")
	}
}

func TestSaveRefusesWhatAnAgentCannotUse(t *testing.T) {
	cases := []struct {
		name   string
		server Server
	}{
		{"no name", Server{Transport: TransportStdio, Command: "npx"}},
		{"a space in the name", Server{Name: "my docs", Transport: TransportStdio, Command: "npx"}},
		{"the server of Overdrive", Server{Name: "Overdrive", Transport: TransportStdio, Command: "npx"}},
		{"no command", Server{Name: "a", Transport: TransportStdio}},
		{"no address", Server{Name: "a", Transport: TransportHTTP}},
		{"a file address", Server{Name: "a", Transport: TransportHTTP, URL: "file:///etc/passwd"}},
		{"no transport", Server{Name: "a", Command: "npx"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := newService().Save(testCase.server); err == nil {
				t.Fatalf("Save(%+v) accepted it", testCase.server)
			}
		})
	}
}

func TestADisabledServerIsNotFoundForTheBots(t *testing.T) {
	service := newService()
	added, _ := service.Save(stdioServer("local"))
	if _, found := service.Find(added.ID); !found {
		t.Fatal("an enabled server is not found")
	}
	if _, err := service.SetEnabled(added.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, found := service.Find(added.ID); found {
		t.Fatal("a disabled server is found")
	}
	if err := service.Delete(added.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(added.ID); err == nil {
		t.Fatal("a server was deleted twice")
	}
}

func TestTestListsTheToolsOfAStdioServerAndKeepsTheCheck(t *testing.T) {
	service := newService()
	added, _ := service.Save(stdioServer("local"))
	tested, err := service.Test(added.ID)
	if err != nil || tested.Check == nil || tested.Check.Error != "" || len(tested.Check.Tools) != 2 || tested.Check.Tools[1].Name != "write" {
		t.Fatalf("Test() = %+v, %v", tested.Check, err)
	}
	if listed, _ := service.List(); listed[0].Check == nil || listed[0].Check.CheckedAt.IsZero() {
		t.Fatalf("the check is not kept: %+v", listed[0])
	}
	// The same connection keeps its check, another one forgets it.
	added.Enabled = false
	if saved, _ := service.Save(added); saved.Check == nil {
		t.Fatal("a switch forgot the check")
	}
	added.Arguments = []string{"-other"}
	if saved, _ := service.Save(added); saved.Check != nil {
		t.Fatal("a new connection kept the old check")
	}
}

func TestTestReportsAServerThatCannotBeReachedAsAResult(t *testing.T) {
	service := newService()
	missing, _ := service.Save(Server{Name: "missing", Transport: TransportStdio, Command: "overdrive-no-such-command"})
	tested, err := service.Test(missing.ID)
	if err != nil || tested.Check == nil || tested.Check.Error == "" || len(tested.Check.Tools) != 0 {
		t.Fatalf("Test() = %+v, %v", tested.Check, err)
	}
}

func TestTestTalksToAnHTTPServer(t *testing.T) {
	for _, streamed := range []bool{false, true} {
		t.Run(fmt.Sprint("streamed ", streamed), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if request.Header.Get("Authorization") != "Bearer token" {
					http.Error(writer, "no", http.StatusUnauthorized)
					return
				}
				var received struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				_ = json.NewDecoder(request.Body).Decode(&received)
				var result string
				switch received.Method {
				case "initialize":
					writer.Header().Set("Mcp-Session-Id", "session-1")
					result = `{"protocolVersion":"2025-06-18"}`
				case "tools/list":
					if request.Header.Get("Mcp-Session-Id") != "session-1" {
						http.Error(writer, "no session", http.StatusBadRequest)
						return
					}
					result = `{"tools":[{"name":"search","description":"Searches"}]}`
				default:
					writer.WriteHeader(http.StatusAccepted)
					return
				}
				body := fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":%s}`, received.ID, result)
				if streamed {
					writer.Header().Set("Content-Type", "text/event-stream")
					body = "event: message\ndata: " + body + "\n\n"
				} else {
					writer.Header().Set("Content-Type", "application/json")
				}
				_, _ = writer.Write([]byte(body))
			}))
			defer server.Close()

			service := newService()
			added, _ := service.Save(Server{Name: "remote", Transport: TransportHTTP, URL: server.URL, Headers: map[string]string{"Authorization": "Bearer token"}, Enabled: true})
			tested, err := service.Test(added.ID)
			if err != nil || tested.Check.Error != "" || len(tested.Check.Tools) != 1 || tested.Check.Tools[0].Name != "search" {
				t.Fatalf("Test() = %+v, %v", tested.Check, err)
			}
			added.Headers = map[string]string{"Authorization": "wrong"}
			service.Save(added)
			refused, _ := service.Test(added.ID)
			if !strings.Contains(refused.Check.Error, "401") {
				t.Fatalf("check = %+v, want the refusal", refused.Check)
			}
		})
	}
}

func TestImportFromClaudeCodeSkipsTheServersAlreadyThere(t *testing.T) {
	directory := t.TempDir()
	home := filepath.Join(directory, "home.json")
	work := filepath.Join(directory, "work.json")
	os.WriteFile(home, []byte(`{"mcpServers":{
		"local":{"type":"stdio","command":"npx","args":["-y","server"],"env":{"KEY":"value"}},
		"remote.docs":{"type":"http","url":"https://example.com/mcp","headers":{"Authorization":"Bearer x"}},
		"legacy":{"type":"sse","url":"https://example.com/sse"}
	}}`), 0o600)
	os.WriteFile(work, []byte(`{"mcpServers":{"local":{"command":"other"},"extra":{"command":"uvx","args":["tool"]}}}`), 0o600)
	service := newService(home, work, filepath.Join(directory, "missing.json"))

	added, err := service.ImportFromClaudeCode()
	if err != nil || len(added) != 3 {
		t.Fatalf("ImportFromClaudeCode() = %+v, %v", added, err)
	}
	listed, _ := service.List()
	byName := map[string]Server{}
	for _, server := range listed {
		byName[server.Name] = server
	}
	if byName["local"].Command != "npx" || byName["local"].Environment["KEY"] != "value" || !byName["local"].Enabled {
		t.Fatalf("local = %+v", byName["local"])
	}
	if remote := byName["remote-docs"]; remote.Transport != TransportHTTP || remote.Headers["Authorization"] != "Bearer x" {
		t.Fatalf("remote-docs = %+v", remote)
	}
	if _, imported := byName["legacy"]; imported {
		t.Fatal("a server over server-sent events was imported")
	}
	again, err := service.ImportFromClaudeCode()
	if err != nil || len(again) != 0 {
		t.Fatalf("a second import added %+v, %v", again, err)
	}
}
