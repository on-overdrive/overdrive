package cli

import (
	"path/filepath"
	"testing"
	"time"
)

func startServer(t *testing.T, connectionFile string) *Server {
	t.Helper()
	server := NewServer(Ports{}, connectionFile)
	server.interval = 10 * time.Millisecond
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Stop)
	return server
}

func waitForAnnouncement(t *testing.T, connectionFile string, server *Server) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if announced, err := readConnection(connectionFile); err == nil && announced.Token == server.token {
			return
		}
	}
	t.Fatal("the server is not announced")
}

func TestServerIsAnnouncedAgainOnceAnotherInstanceIsGone(t *testing.T) {
	cases := map[string]func(second *Server){
		"closed": func(second *Server) { second.Stop() },
		"killed": func(second *Server) {
			second.stopWatching()
			second.watching.Wait()
			_ = second.server.Close()
		},
	}
	for name, leave := range cases {
		t.Run(name, func(t *testing.T) {
			connectionFile := filepath.Join(t.TempDir(), "cli.json")
			first := startServer(t, connectionFile)
			second := startServer(t, connectionFile)
			time.Sleep(100 * time.Millisecond)
			waitForAnnouncement(t, connectionFile, second)
			leave(second)
			waitForAnnouncement(t, connectionFile, first)
		})
	}
}
