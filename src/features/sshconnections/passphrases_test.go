package sshconnections

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"golang.org/x/crypto/ssh"
)

// Variables that make the test binary stand in for ssh: it runs the real one
// with the configuration of the test rather than that of the user.
const (
	realSSHVariable          = "OVERDRIVE_TEST_REAL_SSH"
	sshConfigurationVariable = "OVERDRIVE_TEST_SSH_CONFIGURATION"
)

// TestMain lets ssh run the test binary for the passphrase, as it runs the
// Overdrive executable.
func TestMain(main *testing.M) {
	if standIn := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == "ssh"; IsPasswordPrompt() && !standIn {
		os.Exit(AnswerPasswordPrompt(os.Args[1:], os.Stdout))
	}
	if real := os.Getenv(realSSHVariable); real != "" {
		command := exec.Command(real, append([]string{"-F", os.Getenv(sshConfigurationVariable)}, os.Args[1:]...)...)
		command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
		_ = command.Run()
		os.Exit(command.ProcessState.ExitCode())
	}
	os.Exit(main.Run())
}

func TestKeyOfPrompt(t *testing.T) {
	cases := map[string]string{
		"Enter passphrase for key '/home/pi/.ssh/id': ":            "/home/pi/.ssh/id",
		`Enter passphrase for key 'C:\Users\pi\.ssh\id_ed25519': `: `C:\Users\pi\.ssh\id_ed25519`,
		"pi@example.com's password: ":                              "",
		"(pi@example.com) Enter passphrase for key 'x': ":          "",
		"Enter PIN for authenticator: ":                            "",
	}
	for prompt, expected := range cases {
		if key, found := keyOfPrompt(prompt); key != expected || found != (expected != "") {
			t.Errorf("prompt %q: key = %q, %v", prompt, key, found)
		}
	}
}

func TestAPassphraseAskedAgainDidNotOpenTheKey(t *testing.T) {
	passwords := NewPasswords(memorySecrets{}, "/opt/overdrive", filepath.Join(t.TempDir(), "passwords"))
	environment, release, err := passwords.handOver(context.Background(), Connection{Host: "pi", Authentication: AuthenticationKey}, "open sesame")
	if err != nil {
		t.Fatal(err)
	}
	path := environment[passwordFileVariable]
	for prompt := 1; prompt <= passphrasePrompts; prompt++ {
		// The ssh of a host it jumps through may ask for the same key.
		if locked, found := lockedKeyOf(environment); found {
			t.Fatalf("locked = %+v after %d prompts, want none", locked, prompt-1)
		}
		if passphrase, err := passphraseFor(path, "id"); err != nil || passphrase != "open sesame" {
			t.Fatalf("passphrase = %q, %v", passphrase, err)
		}
	}
	if locked, found := lockedKeyOf(environment); !found || locked != (lockedKey{path: "id", refused: true}) {
		t.Fatalf("locked = %+v, %v", locked, found)
	}
	release()
	if left, _ := filepath.Glob(path + "*"); len(left) > 0 {
		t.Fatalf("files left: %q", left)
	}
}

// lockedHost is a host that accepts one key, locked by a passphrase.
type lockedHost struct {
	connection Connection
	passwords  *Passwords
	// commands counts those that ran, but "true".
	commands atomic.Int32
}

func newLockedHost(t *testing.T, passphrase string) *lockedHost {
	t.Helper()
	realSSH, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("ssh is not installed")
	}
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := ssh.NewPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(private, "", []byte(passphrase))
	if err != nil {
		t.Fatal(err)
	}
	hostKey, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}

	directory := t.TempDir()
	keyFile := filepath.Join(directory, "id_locked")
	configuration := filepath.Join(directory, "configuration")
	content := "IdentityAgent none\nStrictHostKeyChecking no\nUserKnownHostsFile " + filepath.ToSlash(filepath.Join(directory, "hosts")) + "\n"
	for path, data := range map[string][]byte{keyFile: pem.EncodeToMemory(block), configuration: []byte(content)} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	programs := t.TempDir()
	standIn := filepath.Join(programs, "ssh")
	if runtime.GOOS == "windows" {
		standIn += ".exe"
	}
	binary, err := os.ReadFile(executable)
	if err == nil {
		err = os.WriteFile(standIn, binary, 0o700)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", programs+string(filepath.ListSeparator)+os.Getenv("PATH"))
	t.Setenv(realSSHVariable, realSSH)
	t.Setenv(sshConfigurationVariable, configuration)

	host := &lockedHost{passwords: NewPasswords(memorySecrets{}, executable, filepath.Join(directory, "passwords"))}
	server := &ssh.ServerConfig{PublicKeyCallback: func(_ ssh.ConnMetadata, offered ssh.PublicKey) (*ssh.Permissions, error) {
		if !bytes.Equal(offered.Marshal(), accepted.Marshal()) {
			return nil, fmt.Errorf("unknown key")
		}
		return nil, nil
	}}
	server.AddHostKey(hostKey)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			go host.serve(connection, server)
		}
	}()
	host.connection = Connection{
		ID: "connection", Name: "prod", Host: "127.0.0.1", User: "pi", Port: listener.Addr().(*net.TCPAddr).Port,
		IdentityFile: keyFile, Authentication: AuthenticationKey,
	}
	return host
}

// serve answers "ran" to the commands; "fail" ends with the code of a failed ssh.
func (host *lockedHost) serve(connection net.Conn, configuration *ssh.ServerConfig) {
	_, channels, requests, err := ssh.NewServerConn(connection, configuration)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for offered := range channels {
		channel, requests, err := offered.Accept()
		if err != nil {
			return
		}
		go func() {
			for request := range requests {
				if request.Type != "exec" {
					_ = request.Reply(false, nil)
					continue
				}
				var command struct{ Text string }
				_ = ssh.Unmarshal(request.Payload, &command)
				_ = request.Reply(true, nil)
				code := uint32(0)
				if command.Text != "true" {
					host.commands.Add(1)
				}
				if command.Text == "fail" {
					code = sshFailedExitCode
				}
				_, _ = io.WriteString(channel, "ran")
				_, _ = channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Code uint32 }{code}))
				_ = channel.Close()
			}
		}()
	}
}

func TestTheTestOfAConnectionAsksForThePassphraseOfItsKey(t *testing.T) {
	host := newLockedHost(t, "open sesame")
	service := &Service{passwords: host.passwords}

	if _, err := service.TestSettings(host.connection, ""); !failures.Is(err, failures.KindPassphraseNeeded) || !strings.Contains(err.Error(), "type the passphrase") {
		t.Fatalf("without the passphrase: %v", err)
	}
	if _, err := service.TestSettings(host.connection, "wrong"); !failures.Is(err, failures.KindPassphraseNeeded) || !strings.Contains(err.Error(), "does not open") {
		t.Fatalf("with a wrong passphrase: %v", err)
	}
	if _, err := service.TestSettings(host.connection, "open sesame"); err != nil {
		t.Fatalf("with the passphrase: %v", err)
	}
}

func TestAnAgentWaitsForThePassphraseOfTheKey(t *testing.T) {
	host := newLockedHost(t, "open sesame")
	repository := newTestRepository(t)
	if err := repository.Save(host.connection); err != nil {
		t.Fatal(err)
	}
	if err := repository.AddGrant(Grant{ID: "grant", ConnectionID: "connection", TaskID: "task"}); err != nil {
		t.Fatal(err)
	}
	events := recordedEvents{names: make(chan string, 8)}
	gatekeeper := NewGatekeeper(repository, events)
	broker := NewBroker(repository, gatekeeper, NewTunnels(events), oneTask{}, host.passwords)

	type outcome struct {
		result CommandResult
		err    error
	}
	finished := make(chan outcome, 1)
	go func() {
		result, err := broker.Run(context.Background(), "task", "prod", "fail", "", 0)
		finished <- outcome{result, err}
	}()
	for _, typed := range []string{"wrong", "open sesame"} {
		select {
		case <-events.names:
		case early := <-finished:
			t.Fatalf("ended without asking: %+v", early)
		}
		pending := gatekeeper.Pending()
		if len(pending) != 1 || !pending[0].Granted || !pending[0].NeedsPassphrase || pending[0].LockedKey == "" || pending[0].PassphraseRefused != (typed != "wrong") {
			t.Fatalf("pending = %+v", pending)
		}
		if err := gatekeeper.Decide(pending[0].ID, DecisionOnce, ""); !failures.Is(err, failures.KindInvalidInput) {
			t.Fatalf("answered without a passphrase: %v", err)
		}
		if err := gatekeeper.Decide(pending[0].ID, DecisionOnce, typed); err != nil {
			t.Fatal(err)
		}
		<-events.names
	}
	// The command itself failed, with the exit code of ssh: it ran once.
	if got := <-finished; got.err != nil || got.result.Output != "ran" || got.result.ExitCode != sshFailedExitCode || host.commands.Load() != 1 {
		t.Fatalf("outcome = %+v after %d commands", got, host.commands.Load())
	}
}

func TestASavedPassphraseOpensTheKeyWithoutAsking(t *testing.T) {
	host := newLockedHost(t, "open sesame")
	repository := newTestRepository(t)
	if err := repository.AddGrant(Grant{ID: "grant", ConnectionID: "connection", TaskID: "task"}); err != nil {
		t.Fatal(err)
	}
	service := &Service{connections: repository, passwords: host.passwords}
	connection := host.connection
	connection.Authentication = AuthenticationKeySaved
	if _, err := service.SaveConnection(connection, ""); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("saved without the passphrase: %v", err)
	}
	if _, err := service.SaveConnection(connection, "open sesame"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.TestConnection(connection.ID, ""); err != nil {
		t.Fatalf("testing with the saved passphrase: %v", err)
	}
	events := recordedEvents{names: make(chan string, 8)}
	broker := NewBroker(repository, NewGatekeeper(repository, events), NewTunnels(events), oneTask{}, host.passwords)
	if result, err := broker.Run(context.Background(), "task", "prod", "uptime", "", 0); err != nil || result.Output != "ran" {
		t.Fatalf("Run() = %+v, %v", result, err)
	}

	// The passphrase serves neither another key nor as a password.
	for name, change := range map[string]func(*Connection){
		"another key": func(changed *Connection) { changed.IdentityFile = "~/.ssh/other" },
		"a password":  func(changed *Connection) { changed.Authentication = AuthenticationSaved },
	} {
		changed := connection
		change(&changed)
		if _, err := service.SaveConnection(changed, ""); !failures.Is(err, failures.KindInvalidInput) {
			t.Errorf("%s took the saved passphrase: %v", name, err)
		}
	}
}

func TestAPassphraseAskedEachTimeComesWithTheFirstRequest(t *testing.T) {
	host := newLockedHost(t, "open sesame")
	repository := newTestRepository(t)
	host.connection.Authentication = AuthenticationKeyAsk
	if err := repository.Save(host.connection); err != nil {
		t.Fatal(err)
	}
	events := recordedEvents{names: make(chan string, 8)}
	gatekeeper := NewGatekeeper(repository, events)
	broker := NewBroker(repository, gatekeeper, NewTunnels(events), oneTask{}, host.passwords)
	finished := make(chan error, 1)
	go func() {
		_, err := broker.Run(context.Background(), "task", "prod", "uptime", "", 0)
		finished <- err
	}()
	<-events.names
	pending := gatekeeper.Pending()
	if len(pending) != 1 || pending[0].Granted || !pending[0].NeedsPassphrase {
		t.Fatalf("pending = %+v", pending)
	}
	if err := gatekeeper.Decide(pending[0].ID, DecisionOnce, "open sesame"); err != nil {
		t.Fatal(err)
	}
	if err := <-finished; err != nil || host.commands.Load() != 1 {
		t.Fatalf("Run() error = %v after %d commands", err, host.commands.Load())
	}
}

type oneTask struct{}

func (oneTask) Find(taskID string) (Task, error) {
	return Task{ID: taskID, Title: "Task", ProjectID: "project"}, nil
}
