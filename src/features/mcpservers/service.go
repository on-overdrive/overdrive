package mcpservers

import (
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// librarySettingKey keeps the library, as JSON.
	librarySettingKey = "mcpservers.library"
	maximumNameLength = 40
	// reservedName is the MCP server of Overdrive itself, which every agent gets.
	reservedName = "overdrive"
)

// namePattern keeps a name usable as the key of an agent configuration and
// in the name of a tool, such as mcp__<server>__<tool>.
var namePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// invalidNameCharacters are those replaced when a name is imported.
var invalidNameCharacters = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// SettingsStore keeps the library.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// ClaudeCodeFiles tells where Claude Code declares its servers.
type ClaudeCodeFiles interface {
	// ConfigurationFiles returns the .claude.json file of the default Claude
	// account and of each other one.
	ConfigurationFiles() []string
}

// Service keeps the library of servers.
type Service struct {
	mutex    sync.Mutex
	settings SettingsStore
	claude   ClaudeCodeFiles
	// probe connects to a server and lists its tools.
	probe func(server Server) ([]Tool, error)
	now   func() time.Time
}

// NewService keeps the library in the settings.
func NewService(settings SettingsStore, claude ClaudeCodeFiles) *Service {
	return &Service{settings: settings, claude: claude, probe: connectAndList, now: time.Now}
}

// List returns the servers, by name.
func (service *Service) List() ([]Server, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.load()
}

// Save adds a server, when its identifier is empty, or changes one. A change
// of how the server is reached forgets its last check.
func (service *Service) Save(server Server) (Server, error) {
	server, err := server.normalized()
	if err != nil {
		return Server{}, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	servers, err := service.load()
	if err != nil {
		return Server{}, err
	}
	for _, other := range servers {
		if other.ID != server.ID && strings.EqualFold(other.Name, server.Name) {
			return Server{}, failures.New(failures.KindConflict, "another server is named "+server.Name)
		}
	}
	position := slices.IndexFunc(servers, func(other Server) bool { return other.ID == server.ID })
	switch {
	case server.ID == "":
		server.ID = domain.NewIdentifier()
		servers = append(servers, server)
	case position < 0:
		return Server{}, failures.New(failures.KindNotFound, "this server no longer exists")
	default:
		if sameConnection(servers[position], server) {
			server.Check = servers[position].Check
		}
		servers[position] = server
	}
	return server, service.save(servers)
}

// Delete removes a server from the library.
func (service *Service) Delete(serverID string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	servers, err := service.load()
	if err != nil {
		return err
	}
	remaining := slices.DeleteFunc(slices.Clone(servers), func(server Server) bool { return server.ID == serverID })
	if len(remaining) == len(servers) {
		return failures.New(failures.KindNotFound, "this server no longer exists")
	}
	return service.save(remaining)
}

// SetEnabled turns a server on or off: off, no bot gets it.
func (service *Service) SetEnabled(serverID string, enabled bool) (Server, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	servers, err := service.load()
	if err != nil {
		return Server{}, err
	}
	position := slices.IndexFunc(servers, func(server Server) bool { return server.ID == serverID })
	if position < 0 {
		return Server{}, failures.New(failures.KindNotFound, "this server no longer exists")
	}
	servers[position].Enabled = enabled
	return servers[position], service.save(servers)
}

// Find returns a server of the library that is turned on.
func (service *Service) Find(serverID string) (Server, bool) {
	servers, err := service.List()
	if err != nil {
		return Server{}, false
	}
	position := slices.IndexFunc(servers, func(server Server) bool { return server.ID == serverID })
	if position < 0 || !servers[position].Enabled {
		return Server{}, false
	}
	return servers[position], true
}

// Test connects to a server, asks for its tools, and keeps what came of it:
// a server that cannot be reached is a result, not an error.
func (service *Service) Test(serverID string) (Server, error) {
	service.mutex.Lock()
	servers, err := service.load()
	service.mutex.Unlock()
	if err != nil {
		return Server{}, err
	}
	position := slices.IndexFunc(servers, func(server Server) bool { return server.ID == serverID })
	if position < 0 {
		return Server{}, failures.New(failures.KindNotFound, "this server no longer exists")
	}
	tested := servers[position]
	// The connection may take long: the library stays free meanwhile.
	tools, probeErr := service.probe(tested)
	check := &Check{Tools: []Tool{}, CheckedAt: service.now()}
	if probeErr != nil {
		check.Error = probeErr.Error()
	} else if tools != nil {
		check.Tools = tools
	}

	service.mutex.Lock()
	defer service.mutex.Unlock()
	servers, err = service.load()
	if err != nil {
		return Server{}, err
	}
	position = slices.IndexFunc(servers, func(server Server) bool { return server.ID == serverID })
	if position < 0 {
		return Server{}, failures.New(failures.KindNotFound, "this server no longer exists")
	}
	// A server changed during the test keeps no result of the old connection.
	if sameConnection(servers[position], tested) {
		servers[position].Check = check
		return servers[position], service.save(servers)
	}
	return servers[position], nil
}

// ImportFromClaudeCode adds the servers Claude Code declares for the user, in
// its .claude.json and in that of each Claude account, but those already in
// the library under the same name. It returns the servers it added.
func (service *Service) ImportFromClaudeCode() ([]Server, error) {
	declared := []Server{}
	if service.claude != nil {
		for _, path := range service.claude.ConfigurationFiles() {
			found, err := readClaudeServers(path)
			if err != nil {
				return nil, err
			}
			declared = append(declared, found...)
		}
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	servers, err := service.load()
	if err != nil {
		return nil, err
	}
	added := []Server{}
	for _, server := range declared {
		if slices.ContainsFunc(servers, func(other Server) bool { return strings.EqualFold(other.Name, server.Name) }) {
			continue
		}
		server.ID = domain.NewIdentifier()
		servers = append(servers, server)
		added = append(added, server)
	}
	if len(added) == 0 {
		return added, nil
	}
	return added, service.save(servers)
}

// normalized checks a server and tidies it.
func (server Server) normalized() (Server, error) {
	server.Name = strings.TrimSpace(server.Name)
	server.Command = strings.TrimSpace(server.Command)
	server.URL = strings.TrimSpace(server.URL)
	switch {
	case server.Name == "":
		return Server{}, failures.New(failures.KindInvalidInput, "name the server")
	case utf8.RuneCountInString(server.Name) > maximumNameLength:
		return Server{}, failures.New(failures.KindInvalidInput, "the name of a server holds at most 40 characters")
	case !namePattern.MatchString(server.Name):
		return Server{}, failures.New(failures.KindInvalidInput, "a server name holds letters, digits, dashes and underscores only")
	case strings.EqualFold(server.Name, reservedName):
		return Server{}, failures.New(failures.KindInvalidInput, "Overdrive gives its own server to every agent")
	}
	switch server.Transport {
	case TransportStdio:
		if server.Command == "" {
			return Server{}, failures.New(failures.KindInvalidInput, "give the command that starts the server")
		}
		server.URL, server.Headers = "", nil
	case TransportHTTP:
		if !isHTTPURL(server.URL) {
			return Server{}, failures.New(failures.KindInvalidInput, "give the http or https address of the server")
		}
		server.Command, server.Arguments, server.Environment = "", nil, nil
	default:
		return Server{}, failures.New(failures.KindInvalidInput, "choose how the server is reached: stdio or http")
	}
	if server.Arguments == nil {
		server.Arguments = []string{}
	}
	if server.Environment == nil {
		server.Environment = map[string]string{}
	}
	if server.Headers == nil {
		server.Headers = map[string]string{}
	}
	return server, nil
}

// sameConnection reports whether two servers are reached the same way.
func sameConnection(first Server, second Server) bool {
	return first.Transport == second.Transport && first.Command == second.Command && first.URL == second.URL &&
		slices.Equal(first.Arguments, second.Arguments) &&
		maps.Equal(first.Environment, second.Environment) && maps.Equal(first.Headers, second.Headers)
}

func (service *Service) load() ([]Server, error) {
	value, found, err := service.settings.Get(librarySettingKey)
	if err != nil {
		return nil, err
	}
	servers := []Server{}
	if found && value != "" {
		if err := json.Unmarshal([]byte(value), &servers); err != nil {
			return nil, errors.Join(errors.New("reading the library of MCP servers"), err)
		}
	}
	slices.SortFunc(servers, func(first Server, second Server) int {
		return strings.Compare(strings.ToLower(first.Name), strings.ToLower(second.Name))
	})
	return servers, nil
}

func (service *Service) save(servers []Server) error {
	encoded, err := json.Marshal(servers)
	if err != nil {
		return err
	}
	return service.settings.Set(librarySettingKey, string(encoded))
}
