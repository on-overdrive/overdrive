package projectruns

import (
	"reflect"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestAddressScanner(t *testing.T) {
	cases := []struct {
		name   string
		chunks []string
		want   []string
	}{
		{"nothing", []string{"Compiling…\r\n"}, nil},
		{"Angular", []string{"  ➜  Local:   http://localhost:4200/\r\n"}, []string{"http://localhost:4200/"}},
		{"Vite with a bold port", []string{"\x1b[36mhttp://localhost:\x1b[1m5173\x1b[22m/\x1b[39m\r\n"}, []string{"http://localhost:5173/"}},
		{"the network address", []string{"Network: http://192.168.1.20:4200/\r\n"}, nil},
		{"cut between two chunks", []string{"http://localhost:42", "00/\r\n"}, []string{"http://localhost:4200/"}},
		{"the Windows console", []string{"\x1b[4;1HLocal:\x1b[3Chttp://localhost:4200/\x1b[6;1Hpress h"}, []string{"http://localhost:4200/"}},
		{"Spring Boot", []string{"Tomcat started on port 8080 (http) with context path '/api'\r\n"}, []string{"http://localhost:8080/api"}},
		{"Spring Boot without a path", []string{"Tomcat started on port 8080 (http) with context path '/'\r\n"}, []string{"http://localhost:8080/"}},
		{"older Spring Boot", []string{"Tomcat started on port(s): 8443 (https) with context path ''\r\n"}, []string{"https://localhost:8443"}},
		{"Spring Boot before it listens", []string{"Tomcat initialized with port 8080 (http)\r\n"}, nil},
		{"live reload", []string{"LiveReload server is running on port 35729\r\n"}, nil},
		{"Go", []string{"listening on :8080\r\n"}, []string{"http://localhost:8080"}},
		{"ASP.NET", []string{"Now listening on: https://localhost:7001\r\n"}, []string{"https://localhost:7001"}},
		{"Python", []string{"Serving HTTP on 0.0.0.0 port 8000 (http://0.0.0.0:8000/) ...\r\n"}, []string{"http://localhost:8000/"}},
		{"end of a sentence", []string{"Open http://localhost:3000/app.\r\n"}, []string{"http://localhost:3000/app"}},
		{"requests in the logs", []string{"http://localhost:3000\r\nGET http://localhost:3000/a\r\n"}, []string{"http://localhost:3000"}},
		{"two servers", []string{"http://localhost:3000\r\nhttp://127.0.0.1:8080\r\n"}, []string{"http://localhost:3000", "http://127.0.0.1:8080"}},
		{"a long unfinished line", []string{strings.Repeat("x", 3*maximumPendingLength), "\nhttp://localhost:3000\n"}, []string{"http://localhost:3000"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			scanner := &addressScanner{}
			for _, chunk := range testCase.chunks {
				scanner.scan([]byte(chunk))
			}
			if !reflect.DeepEqual(scanner.found, testCase.want) {
				t.Errorf("found %q, want %q", scanner.found, testCase.want)
			}
		})
	}
}

func TestRunTellsItsAddresses(t *testing.T) {
	service, _, published := newAgentRuns(memorySettings{})
	request := AgentRunRequest{TaskID: "task", WorkspaceDirectory: t.TempDir(), Command: "make run"}
	if _, err := RunForAgent(service, request); err != nil {
		t.Fatal(err)
	}
	terminalID := published.changes[0].TerminalID
	service.ObserveOutput(terminalID, "task", []byte("http://localhost:4200/\n"))
	service.ObserveOutput("another terminal", "task", []byte("http://localhost:5000/\n"))
	want := []string{"http://localhost:4200/"}
	if got := service.Runs()[0].Addresses; !reflect.DeepEqual(got, want) {
		t.Fatalf("Runs() tells %q", got)
	}

	after, _, _ := newAgentRuns(memorySettings{})
	TakeOver(after, HandOver(service), map[string]bool{terminalID: true})
	if got := after.Runs()[0].Addresses; !reflect.DeepEqual(got, want) {
		t.Fatalf("after a restart, Runs() tells %q", got)
	}

	// A new run may answer elsewhere: the addresses of the last one go first.
	if _, err := RunForAgent(service, request); err != nil {
		t.Fatal(err)
	}
	wantPublished := []domain.ProjectRunAddressesEvent{
		{TerminalID: terminalID, Addresses: []string{}},
		{TerminalID: terminalID, Addresses: want},
		{TerminalID: terminalID, Addresses: []string{}},
	}
	if !reflect.DeepEqual(published.addresses, wantPublished) {
		t.Errorf("published %+v", published.addresses)
	}
}
