package sshconnections

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type memorySecrets map[string]string

func (secrets memorySecrets) Get(name string) (string, bool, error) {
	value, found := secrets[name]
	return value, found, nil
}

func (secrets memorySecrets) Set(name string, value string) error {
	secrets[name] = value
	return nil
}

func (secrets memorySecrets) Delete(name string) error {
	delete(secrets, name)
	return nil
}

func TestAPasswordAnswersOnlyTheHostItIsFor(t *testing.T) {
	cases := []struct {
		prompt   string
		answered bool
	}{
		{"pi@Example.com's password: ", true},
		{"(pi@example.com) Password: ", true},
		{"(pi@example.com) Verification code: ", false},
		{"pi@bastion's password: ", false},
		{"pi@bad-example.com's password: ", false},
		{"pi@example.com.evil's password: ", false},
		// The text after the parentheses is chosen by the server that asks.
		{"(pi@bastion) pi@example.com's password:", false},
		{"Enter passphrase for key '/home/pi/.ssh/id': ", false},
		{"", false},
	}
	for _, current := range cases {
		if answered := asksPasswordOf(current.prompt, "example.com"); answered != current.answered {
			t.Errorf("prompt %q: answered = %v", current.prompt, answered)
		}
	}
}

func TestSSHGetsThePasswordOnceThroughAPrivateFile(t *testing.T) {
	passwords := NewPasswords(memorySecrets{}, "/opt/overdrive", filepath.Join(t.TempDir(), "passwords"))
	connection := Connection{Host: "127.0.0.1", User: "pi", Authentication: AuthenticationAsk}
	environment, release, err := passwords.handOver(context.Background(), connection, "s3cret é")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	for name, value := range environment {
		if strings.Contains(value, "s3cret") {
			t.Fatalf("%s shows the password", name)
		}
	}
	path := environment[passwordFileVariable]
	information, err := os.Stat(path)
	// Windows keeps the temporary folder of the user private by itself.
	if err != nil || (runtime.GOOS != "windows" && information.Mode().Perm()&0o077 != 0) {
		t.Fatalf("file = %v, %v, want it private", information, err)
	}
	t.Setenv(passwordFileVariable, path)

	output := &bytes.Buffer{}
	if code := AnswerPasswordPrompt([]string{"Are you sure you want to continue connecting (yes/no/[fingerprint])? "}, output); code == 0 || output.Len() > 0 {
		t.Fatalf("host key accepted: %d, %q", code, output)
	}
	if code := AnswerPasswordPrompt([]string{"pi@bastion's password: "}, output); code == 0 || output.Len() > 0 {
		t.Fatalf("another host got an answer: %d, %q", code, output)
	}
	if code := AnswerPasswordPrompt([]string{"pi@127.0.0.1's password: "}, output); code != 0 || output.String() != "s3cret é\n" {
		t.Fatalf("answer = %d, %q", code, output)
	}
	output.Reset()
	if code := AnswerPasswordPrompt([]string{"pi@127.0.0.1's password: "}, output); code == 0 || output.Len() > 0 {
		t.Fatalf("a refused password was given again: %d, %q", code, output)
	}
}

func TestPasswordArgumentsLetSSHAskOnce(t *testing.T) {
	connection := Connection{Host: "prod", IdentityFile: "~/.ssh/key", Authentication: AuthenticationSaved}
	for _, arguments := range [][]string{runArguments(connection, "true"), uploadArguments(connection, "a", "b")} {
		if slices.Contains(arguments, "-B") || slices.Contains(arguments, "BatchMode=yes") || slices.Contains(arguments, "-i") {
			t.Errorf("arguments = %q keep ssh from asking", arguments)
		}
		if !slices.Contains(arguments, "NumberOfPasswordPrompts=1") {
			t.Errorf("arguments = %q ask several times", arguments)
		}
	}
}

func TestHostOfConfigurationPrefersTheKeyAlias(t *testing.T) {
	if host := hostOfConfiguration("host prod\nhostname 10.0.0.4\nport 22\n"); host != "10.0.0.4" {
		t.Fatalf("host = %q", host)
	}
	if host := hostOfConfiguration("hostkeyalias api\r\nhostname 10.0.0.4\r\n"); host != "api" {
		t.Fatalf("host = %q", host)
	}
}

func TestTheSavedPasswordFollowsTheSettingsOfItsConnection(t *testing.T) {
	stored := memorySecrets{}
	service := &Service{connections: newTestRepository(t), passwords: NewPasswords(stored, "/opt/overdrive", t.TempDir())}
	connection := Connection{Name: "pi", Host: "pi.local", Authentication: AuthenticationSaved}
	if _, err := service.SaveConnection(connection, ""); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("saved without a password: %v", err)
	}
	connection, err := service.SaveConnection(connection, "motdepassé")
	if err != nil {
		t.Fatal(err)
	}
	if password, err := service.passwordFor(connection, ""); err != nil || password != "motdepassé" {
		t.Fatalf("password = %q, %v", password, err)
	}
	// Another setting keeps the password; another host must not receive it.
	connection.Description = "changed"
	if _, err := service.SaveConnection(connection, ""); err != nil {
		t.Fatal(err)
	}
	moved := connection
	moved.Host = "elsewhere"
	if _, err := service.TestSettings(moved, ""); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("tested another host with the saved password: %v", err)
	}
	connection.Authentication = AuthenticationAsk
	if _, err := service.SaveConnection(connection, "typed for a test"); err != nil || len(stored) != 0 {
		t.Fatalf("secrets = %v, %v, want none once the password is asked for", stored, err)
	}
	connection.Authentication = AuthenticationSaved
	if _, err := service.SaveConnection(connection, "again"); err != nil || len(stored) != 1 {
		t.Fatalf("secrets = %v, %v", stored, err)
	}
	if err := service.DeleteConnection(connection.ID); err != nil || len(stored) != 0 {
		t.Fatalf("secrets = %v, %v, want none once deleted", stored, err)
	}
}

func TestAGrantStillAsksForThePassword(t *testing.T) {
	repository := newTestRepository(t)
	if err := repository.AddGrant(Grant{ID: "grant", ConnectionID: "connection", TaskID: "task"}); err != nil {
		t.Fatal(err)
	}
	events := recordedEvents{names: make(chan string, 4)}
	gatekeeper := NewGatekeeper(repository, events)
	type outcome struct {
		password string
		err      error
	}
	result := make(chan outcome, 1)
	asked := request("task")
	asked.NeedsPassword = true
	go func() {
		password, err := gatekeeper.Authorize(context.Background(), asked)
		result <- outcome{password, err}
	}()
	<-events.names
	pending := gatekeeper.Pending()
	if len(pending) != 1 || !pending[0].Granted || !pending[0].NeedsPassword {
		t.Fatalf("pending = %+v", pending)
	}
	if err := gatekeeper.Decide(pending[0].ID, DecisionOnce, ""); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("allowed without the password: %v", err)
	}
	if err := gatekeeper.Decide(pending[0].ID, DecisionOnce, "typed"); err != nil {
		t.Fatal(err)
	}
	if got := <-result; got.err != nil || got.password != "typed" {
		t.Fatalf("outcome = %+v", got)
	}
}
