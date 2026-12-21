package sshconnections

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// maximumPort is the highest TCP port.
const maximumPort = 65535

// testTimeout bounds the command that checks a connection.
const testTimeout = 20 * time.Second

// namePattern keeps names easy for an agent to type in a command.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// Service lets the frontend manage the connections, answer the requests of
// agents and see the tunnels.
type Service struct {
	connections *Repository
	gatekeeper  *Gatekeeper
	tunnels     *Tunnels
	tasks       Tasks
	projects    Projects
	terminals   Terminals
	passwords   *Passwords
}

// NewService returns the service of the SSH connections.
func NewService(connections *Repository, gatekeeper *Gatekeeper, tunnels *Tunnels, tasks Tasks, projects Projects, terminals Terminals, passwords *Passwords) *Service {
	return &Service{connections: connections, gatekeeper: gatekeeper, tunnels: tunnels, tasks: tasks, projects: projects, terminals: terminals, passwords: passwords}
}

// OpenSession connects the user to the host in a new terminal, where they
// can type a password or a passphrase. A saved password is typed for them.
func (service *Service) OpenSession(connectionID string, terminalID string) error {
	connection, err := service.connections.Find(connectionID)
	if err != nil {
		return err
	}
	if !connection.savesSecret() {
		return service.terminals.StartSession(terminalID, connection.Name, sessionArguments(connection), nil)
	}
	password, err := service.passwords.saved(connection)
	if err != nil {
		return err
	}
	environment, release, err := service.passwords.handOver(context.Background(), connection, password)
	if err != nil {
		return err
	}
	environment[terminalVariable] = "1"
	if err := service.terminals.StartSession(terminalID, connection.Name, sessionArguments(connection), environment); err != nil {
		release()
		return err
	}
	time.AfterFunc(sessionPasswordLifetime, release)
	return nil
}

// Connections returns every connection.
func (service *Service) Connections() ([]Connection, error) {
	return service.connections.List()
}

// SaveConnection creates the connection, or updates it when it has an
// identifier. The password is kept only when the connection saves it; empty
// keeps the one saved before for the same host.
func (service *Service) SaveConnection(connection Connection, password string) (Connection, error) {
	connection = normalized(connection)
	if err := validate(connection); err != nil {
		return Connection{}, err
	}
	if err := service.checkPassword(connection, password); err != nil {
		return Connection{}, err
	}
	if connection.ID == "" {
		connection.ID = domain.NewIdentifier()
		connection.CreatedAt = time.Now()
	} else {
		existing, err := service.connections.Find(connection.ID)
		if err != nil {
			return Connection{}, err
		}
		connection.CreatedAt = existing.CreatedAt
	}
	if err := service.connections.Save(connection); err != nil {
		return Connection{}, err
	}
	return connection, service.keepPassword(connection, password)
}

// checkPassword refuses to save a connection whose password is missing.
func (service *Service) checkPassword(connection Connection, password string) error {
	if !connection.savesSecret() {
		return nil
	}
	if password != "" {
		return validatePassword(password)
	}
	_, err := service.passwordFor(connection, "")
	return err
}

func (service *Service) keepPassword(connection Connection, password string) error {
	if !connection.savesSecret() {
		return service.passwords.forget(connection.ID)
	}
	if password == "" {
		return nil
	}
	return service.passwords.save(connection.ID, password)
}

// passwordFor returns the password typed or, without one, the one saved. The
// saved one serves only the host, or the key, it was saved for. A key may need
// no passphrase: none typed is a failure only when it is to be saved.
func (service *Service) passwordFor(connection Connection, typed string) (string, error) {
	if !connection.usesPassword() && !connection.savesSecret() {
		return typed, validatePassword(typed)
	}
	if typed != "" {
		return typed, validatePassword(typed)
	}
	missing := failures.New(failures.KindInvalidInput, "type the "+connection.secretName())
	if !connection.savesSecret() || connection.ID == "" {
		return "", missing
	}
	existing, err := service.connections.Find(connection.ID)
	if err != nil {
		return "", err
	}
	if !existing.sharesSecretWith(connection) {
		return "", missing
	}
	return service.passwords.saved(existing)
}

// DeleteConnection removes the connection, its grants and its password.
func (service *Service) DeleteConnection(connectionID string) error {
	if err := service.connections.Delete(connectionID); err != nil {
		return err
	}
	return service.passwords.forget(connectionID)
}

// TestConnection connects to the host and runs nothing, to check the saved
// settings and the keys. The password is needed when the connection asks for
// it each time. With a key, it is the passphrase: the test fails with
// KindPassphraseNeeded when the key needs one.
func (service *Service) TestConnection(connectionID string, password string) (CommandResult, error) {
	connection, err := service.connections.Find(connectionID)
	if err != nil {
		return CommandResult{}, err
	}
	return service.testConnection(connection, password)
}

// TestSettings checks settings not saved yet, as TestConnection checks saved
// ones: the user tries them before saving. The name is not needed.
func (service *Service) TestSettings(connection Connection, password string) (CommandResult, error) {
	connection = normalized(connection)
	if connection.Name == "" {
		connection.Name = "draft"
	}
	if err := validate(connection); err != nil {
		return CommandResult{}, err
	}
	return service.testConnection(connection, password)
}

func (service *Service) testConnection(connection Connection, typed string) (CommandResult, error) {
	password, err := service.passwordFor(connection, typed)
	if err != nil {
		return CommandResult{}, err
	}
	environment, release, err := service.passwords.handOver(context.Background(), connection, password)
	if err != nil {
		return CommandResult{}, err
	}
	defer release()
	result, err := execute(context.Background(), runArguments(connection, "true"), environment, testTimeout)
	if err != nil {
		return CommandResult{}, err
	}
	if result.TimedOut {
		return result, failures.New(failures.KindInvalidInput, "the host did not answer in time")
	}
	if locked, found := lockedKeyOf(environment); found && result.ExitCode == sshFailedExitCode && !connection.usesPassword() {
		return result, failures.New(failures.KindPassphraseNeeded, locked.explanation())
	}
	if result.ExitCode != 0 && connection.usesPassword() && strings.Contains(result.Errors, "Permission denied") {
		return result, failures.New(failures.KindInvalidInput, "the host refused the password, or does not accept passwords")
	}
	if result.ExitCode != 0 {
		return result, failures.New(failures.KindInvalidInput, explainSSHFailure(result.Errors))
	}
	return result, nil
}

// sshFailureHints say what to do about the usual failures of ssh, found by
// what it prints.
var sshFailureHints = []struct {
	printed string
	hint    string
}{
	{"Permission denied", "the host refused the key: choose the key file, or add it to the agent with ssh-add"},
	{"Host key verification failed", "the key of the host is not known yet: connect once from a terminal to accept it"},
	{"REMOTE HOST IDENTIFICATION HAS CHANGED", "the key of the host changed since the last connection: check it, then update known_hosts"},
	{"Could not resolve hostname", "the host name is unknown: check it, or the Host of your ssh configuration"},
	{"Connection refused", "nothing answers on this port: check the port and that ssh runs on the host"},
	{"timed out", "the host did not answer: check the address, the network or a VPN"},
	{"No route to host", "the host cannot be reached from this network"},
	{"no such identity", "the key file does not exist"},
	{"bad permissions", "the key file is readable by others: ssh wants it private (chmod 600)"},
}

// explainSSHFailure turns what ssh printed into a sentence on what to do,
// followed by the line of ssh that tells it.
func explainSSHFailure(printed string) string {
	lines := strings.Split(strings.TrimSpace(printed), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	for _, known := range sshFailureHints {
		if strings.Contains(strings.ToLower(printed), strings.ToLower(known.printed)) {
			if last == "" {
				return known.hint
			}
			return known.hint + " (" + last + ")"
		}
	}
	if last == "" {
		return "ssh failed"
	}
	return last
}

// KeysDirectory is where ssh keeps the keys of the user, where choosing a key
// file starts.
func (service *Service) KeysDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ssh")
}

// PendingRequests returns the requests of agents waiting for an answer.
func (service *Service) PendingRequests() []AccessRequest {
	return service.gatekeeper.Pending()
}

// Decide answers the request of an agent, with the password or the passphrase
// when it needs one.
func (service *Service) Decide(requestID string, decision Decision, password string) error {
	return service.gatekeeper.Decide(requestID, decision, password)
}

// Grants returns every grant, named after its task or project.
func (service *Service) Grants() ([]Grant, error) {
	grants, err := service.connections.Grants()
	if err != nil {
		return nil, err
	}
	for index, grant := range grants {
		grants[index].Subject = service.subject(grant)
	}
	return grants, nil
}

// RevokeGrant makes agents ask again.
func (service *Service) RevokeGrant(grantID string) error {
	return service.connections.DeleteGrant(grantID)
}

// Tunnels returns the open tunnels.
func (service *Service) Tunnels() []Tunnel {
	return service.tunnels.List()
}

// CloseTunnel closes a tunnel.
func (service *Service) CloseTunnel(tunnelID string) {
	service.tunnels.Close(tunnelID)
}

func (service *Service) subject(grant Grant) string {
	if grant.TaskID != "" {
		if task, err := service.tasks.Find(grant.TaskID); err == nil {
			return task.Title
		}
		return grant.TaskID
	}
	if name, err := service.projects.Name(grant.ProjectID); err == nil {
		return name
	}
	return grant.ProjectID
}

func validate(connection Connection) error {
	switch {
	case !namePattern.MatchString(connection.Name):
		return failures.New(failures.KindInvalidInput, "name the connection with letters, digits, dots, dashes and underscores")
	case connection.Host == "":
		return failures.New(failures.KindInvalidInput, "give the host, or a Host of your ssh configuration")
	case strings.HasPrefix(connection.Host, "-") || strings.ContainsAny(connection.Host, " \t\n"):
		return failures.New(failures.KindInvalidInput, connection.Host+" is not a host name")
	case strings.HasPrefix(connection.User, "-") || strings.ContainsAny(connection.User, " \t\n@"):
		return failures.New(failures.KindInvalidInput, connection.User+" is not a user name")
	case connection.Port < 0 || connection.Port > maximumPort:
		return failures.New(failures.KindInvalidInput, "the port goes from 1 to 65535")
	case !slices.Contains([]Authentication{AuthenticationKey, AuthenticationKeyAsk, AuthenticationKeySaved, AuthenticationAsk, AuthenticationSaved}, connection.Authentication):
		return failures.New(failures.KindInvalidInput, "unknown authentication "+string(connection.Authentication))
	}
	return nil
}

// normalized trims the settings as typed.
func normalized(connection Connection) Connection {
	connection.Name = strings.TrimSpace(connection.Name)
	connection.Host = strings.TrimSpace(connection.Host)
	connection.User = strings.TrimSpace(connection.User)
	connection.IdentityFile = strings.TrimSpace(connection.IdentityFile)
	if connection.Authentication == "" {
		connection.Authentication = AuthenticationKey
	}
	connection.Description = strings.TrimSpace(connection.Description)
	return connection
}
