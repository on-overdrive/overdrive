package sshconnections

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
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
}

// NewService returns the service of the SSH connections.
func NewService(connections *Repository, gatekeeper *Gatekeeper, tunnels *Tunnels, tasks Tasks, projects Projects, terminals Terminals) *Service {
	return &Service{connections: connections, gatekeeper: gatekeeper, tunnels: tunnels, tasks: tasks, projects: projects, terminals: terminals}
}

// OpenSession connects the user to the host in a new terminal, where they
// can type a password or a passphrase.
func (service *Service) OpenSession(connectionID string, terminalID string) error {
	connection, err := service.connections.Find(connectionID)
	if err != nil {
		return err
	}
	return service.terminals.StartSession(terminalID, connection.Name, sessionArguments(connection))
}

// Connections returns every connection.
func (service *Service) Connections() ([]Connection, error) {
	return service.connections.List()
}

// SaveConnection creates the connection, or updates it when it has an
// identifier.
func (service *Service) SaveConnection(connection Connection) (Connection, error) {
	connection = normalized(connection)
	if err := validate(connection); err != nil {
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
	return connection, nil
}

// DeleteConnection removes the connection and its grants.
func (service *Service) DeleteConnection(connectionID string) error {
	return service.connections.Delete(connectionID)
}

// TestConnection connects to the host and runs nothing, to check the saved
// settings and the keys.
func (service *Service) TestConnection(connectionID string) (CommandResult, error) {
	connection, err := service.connections.Find(connectionID)
	if err != nil {
		return CommandResult{}, err
	}
	return testConnection(connection)
}

// TestSettings checks settings not saved yet, as TestConnection checks saved
// ones: the user tries them before saving. The name is not needed.
func (service *Service) TestSettings(connection Connection) (CommandResult, error) {
	connection = normalized(connection)
	if connection.Name == "" {
		connection.Name = "draft"
	}
	if err := validate(connection); err != nil {
		return CommandResult{}, err
	}
	return testConnection(connection)
}

func testConnection(connection Connection) (CommandResult, error) {
	result, err := execute(context.Background(), runArguments(connection, "true"), testTimeout)
	if err != nil {
		return CommandResult{}, err
	}
	if result.TimedOut {
		return result, failures.New(failures.KindInvalidInput, "the host did not answer in time")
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

// Decide answers the request of an agent.
func (service *Service) Decide(requestID string, decision Decision) error {
	return service.gatekeeper.Decide(requestID, decision)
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
	}
	return nil
}

// normalized trims the settings as typed.
func normalized(connection Connection) Connection {
	connection.Name = strings.TrimSpace(connection.Name)
	connection.Host = strings.TrimSpace(connection.Host)
	connection.User = strings.TrimSpace(connection.User)
	connection.IdentityFile = strings.TrimSpace(connection.IdentityFile)
	connection.Description = strings.TrimSpace(connection.Description)
	return connection
}
