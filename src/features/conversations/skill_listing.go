package conversations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// skillListingType marks the lines where Claude Code records the skills it
// offers to the model.
const skillListingType = "skill_listing"

// claudeSkillListing is the attachment of such a line. Content holds an
// entry "- name: description" for each name, in the same order, whose
// description may run over several lines.
type claudeSkillListing struct {
	Type      string   `json:"type"`
	Content   string   `json:"content"`
	Names     []string `json:"names"`
	IsInitial bool     `json:"isInitial"`
}

type cachedSkills struct {
	revision string
	skills   []Command
}

// listedSkills returns the skills Claude Code recorded in the transcript of
// the agent of a terminal. They include those no folder of the user holds:
// its own, and those of plugins and of claude.ai. There are none until the
// agent receives a first message.
func (service *Service) listedSkills(taskID string, terminalID string) ([]Command, error) {
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil || !found || session.ProviderIdentifier != "claude-code" {
		return nil, err
	}
	path := service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading the transcript: %w", err)
	}
	defer func() { _ = file.Close() }()
	information, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("reading the transcript: %w", err)
	}
	revision := fmt.Sprintf("%d:%d", information.Size(), information.ModTime().UnixNano())
	service.mutex.Lock()
	cached, found := service.skills[path]
	service.mutex.Unlock()
	if found && cached.revision == revision {
		return cached.skills, nil
	}
	skills, err := readClaudeSkills(file)
	if err != nil {
		return nil, fmt.Errorf("reading the transcript: %w", err)
	}
	service.mutex.Lock()
	service.skills[path] = cachedSkills{revision: revision, skills: skills}
	service.mutex.Unlock()
	return skills, nil
}

// readClaudeSkills reads the skills listed in a Claude Code transcript: the
// latest whole listing, then those added since.
func readClaudeSkills(reader io.Reader) ([]Command, error) {
	skills := []Command{}
	err := eachLine(reader, func(raw []byte) {
		// Transcripts weigh tens of megabytes: only these lines are decoded.
		if !bytes.Contains(raw, []byte(skillListingType)) {
			return
		}
		var line struct {
			IsSidechain bool                `json:"isSidechain"`
			Attachment  *claudeSkillListing `json:"attachment"`
		}
		if json.Unmarshal(raw, &line) != nil || line.IsSidechain || line.Attachment == nil || line.Attachment.Type != skillListingType {
			return
		}
		if line.Attachment.IsInitial {
			skills = []Command{}
		}
		skills = append(skills, line.Attachment.commands()...)
	})
	return skills, err
}

// commands returns the skills of the listing. Some are typed under another
// name, given in brackets as in "- ship-local (ship): description".
func (listing claudeSkillListing) commands() []Command {
	commands := []Command{}
	rest := "\n" + listing.Content
	for _, name := range listing.Names {
		command := Command{Name: name, Source: "skill"}
		entry := regexp.MustCompile(`\n- ` + regexp.QuoteMeta(name) + `(?: \(([^\s()]+)\))?: ([^\n]*)`)
		if bounds := entry.FindStringSubmatchIndex(rest); bounds != nil {
			if bounds[2] >= 0 {
				command.Name = rest[bounds[2]:bounds[3]]
			}
			command.Description = firstLine(strings.TrimSpace(rest[bounds[4]:bounds[5]]))
			rest = rest[bounds[1]:]
		}
		commands = append(commands, command)
	}
	return commands
}
