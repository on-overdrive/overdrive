package bots

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Service creates the bots and opens conversations with them.
type Service struct {
	store        store
	projects     Projects
	workspaces   Workspaces
	sessions     Sessions
	trust        FolderTrust
	schedules    Schedules
	settings     Settings
	prompts      FirstPrompts
	tokens       TokenCounter
	transcripts  Transcripts
	messageTimes messageTimes
	publisher    eventbus.Publisher
	mutex        sync.Mutex
	background   background
}

// NewService returns the bots service, keeping the bots in the directory.
func NewService(directory string, projects Projects, workspaces Workspaces, sessions Sessions, trust FolderTrust, schedules Schedules, settings Settings, prompts FirstPrompts, tokens TokenCounter, publisher eventbus.Publisher) *Service {
	return &Service{
		store: store{directory: directory}, projects: projects, workspaces: workspaces,
		sessions: sessions, trust: trust, schedules: schedules, settings: settings, prompts: prompts, tokens: tokens, publisher: publisher,
	}
}

// List returns the bots, the oldest first.
func (service *Service) List() ([]Bot, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bots, err := service.store.list()
	if err != nil {
		return nil, err
	}
	for index := range bots {
		// A bot whose workspace cannot be made still shows, to be fixed or deleted.
		if attached, err := service.attach(bots[index]); err == nil {
			bots[index] = attached
		}
	}
	return bots, nil
}

// Create makes the folder of a new bot and registers it.
func (service *Service) Create(draft Draft) (Bot, error) {
	draft, err := draft.normalized()
	if err != nil {
		return Bot{}, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if err := service.checkNameFree(draft.Name, ""); err != nil {
		return Bot{}, err
	}
	identifier := domain.NewIdentifier()
	// A new bot goes at the end of the bots that are not pinned.
	others, err := service.store.list()
	if err != nil {
		return Bot{}, err
	}
	order := 1
	for _, other := range others {
		order = max(order, other.Order+1)
	}
	bot := Bot{Order: order,
		ID: identifier, Name: draft.Name, ProviderIdentifier: draft.ProviderIdentifier, Avatar: draft.Avatar, AgentSettings: draft.AgentSettings,
		Folder: service.store.folderOf(identifier), CreatedAt: time.Now(),
	}
	if err := service.store.write(bot); err != nil {
		return Bot{}, err
	}
	if err := service.store.writeSoul(bot.ID, withTemperament("", draft.Avatar.Temperament)); err != nil {
		return Bot{}, err
	}
	return service.attach(bot)
}

// Update changes the name, agent, face and settings of a bot. Another temperament
// changes its section of soul.md, and nothing else in it.
func (service *Service) Update(botID string, draft Draft) (Bot, error) {
	draft, err := draft.normalized()
	if err != nil {
		return Bot{}, err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bot, err := service.store.read(botID)
	if err != nil {
		return Bot{}, failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	if err := service.checkNameFree(draft.Name, botID); err != nil {
		return Bot{}, err
	}
	previousTemperament := bot.Avatar.Temperament
	bot.Name, bot.ProviderIdentifier, bot.Avatar, bot.AgentSettings = draft.Name, draft.ProviderIdentifier, draft.Avatar, draft.AgentSettings
	if err := service.store.write(bot); err != nil {
		return Bot{}, err
	}
	// The user may have reworded the section of the same temperament.
	if draft.Avatar.Temperament != previousTemperament {
		if err := service.rewriteTemperament(botID, draft.Avatar.Temperament); err != nil {
			return Bot{}, err
		}
	}
	return service.attach(bot)
}

func (service *Service) rewriteTemperament(botID string, temperament string) error {
	// The user took the section out of soul.md: the file is theirs alone.
	if saved, err := service.store.readConfiguration(botID); err == nil && saved.SoulOwned {
		return nil
	}
	soul, err := service.store.soul(botID)
	if err != nil {
		return fmt.Errorf("reading the soul of the bot: %w", err)
	}
	return service.store.writeSoul(botID, withTemperament(soul, temperament))
}

// Soul returns the soul.md of a bot, to show it.
func (service *Service) Soul(botID string) (string, error) {
	soul, err := service.store.soul(botID)
	return withoutMarks(soul), err
}

// SoulSource returns soul.md as it is written, with the marks of its
// temperament, for an editor to show and give back to SetSoul.
func (service *Service) SoulSource(botID string) (string, error) {
	return service.store.soul(botID)
}

// SetSoul replaces soul.md with the text the user edited. While the marks of
// the temperament stay in it, another temperament rewrites that section and
// nothing else; once the user removed them, Overdrive no longer touches it.
func (service *Service) SetSoul(botID string, soul string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if _, err := service.store.read(botID); err != nil {
		return failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	if len(soul) > maximumSoulLength {
		return failures.New(failures.KindInvalidInput, "the soul of a bot holds at most 200 kilobytes")
	}
	saved, err := service.store.readConfiguration(botID)
	if err != nil {
		return err
	}
	saved.SoulOwned = !temperamentSection.MatchString(soul)
	if err := service.store.writeConfiguration(botID, saved); err != nil {
		return err
	}
	return service.store.writeSoul(botID, soul)
}

// SoulFile returns the path of the soul.md of a bot, created when missing,
// for the user to open it in an editor: Overdrive does not edit it.
func (service *Service) SoulFile(botID string) (string, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bot, err := service.store.read(botID)
	if err != nil {
		return "", failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	path := filepath.Join(bot.Folder, soulFileName)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return path, service.store.writeSoul(botID, withTemperament("", bot.Avatar.Temperament))
	}
	return path, nil
}

// Delete forgets a bot and removes its folder, with its memory.
func (service *Service) Delete(botID string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bot, err := service.store.read(botID)
	if err != nil {
		return failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	if bot.ProjectID != "" {
		if err := service.projects.Remove(bot.ProjectID); err != nil {
			return err
		}
	}
	if filepath.Dir(bot.Folder) != filepath.Clean(service.store.directory) {
		return failures.New(failures.KindConflict, "the folder of the bot is not where bots live")
	}
	if err := os.RemoveAll(bot.Folder); err != nil {
		return fmt.Errorf("removing the folder of the bot: %w", err)
	}
	return nil
}

// Conversations returns the conversations with a bot, the newest first.
func (service *Service) Conversations(botID string) ([]Conversation, error) {
	bot, err := service.bot(botID)
	if err != nil {
		return nil, err
	}
	sessions, err := service.sessions.List(bot.TaskID)
	if err != nil {
		return nil, err
	}
	conversations := make([]Conversation, 0, len(sessions))
	service.mutex.Lock()
	titles := service.store.titles(botID)
	service.mutex.Unlock()
	hidden := service.hiddenJobs(botID)
	existing := map[string]bool{}
	for _, session := range sessions {
		existing[session.TerminalID] = true
	}
	// A conversation gone from disk leaves nothing in the folders or the pins.
	service.forgetConversations(botID, existing)
	service.mutex.Lock()
	arrangement := service.store.organization(botID)
	service.mutex.Unlock()
	for _, session := range sessions {
		if hidden[session.TerminalID] || service.background.hidden(session.TerminalID) {
			continue
		}
		title, named := titles[session.TerminalID]
		if !named && service.prompts != nil && session.ProviderSessionIdentifier != "" {
			// Opened empty: the first message the user wrote names it, once.
			if title = titleOf(service.prompts.FirstPrompt(session.ProviderIdentifier, session.ProviderSessionIdentifier)); title != "" {
				service.setTitle(botID, session.TerminalID, title)
				titles[session.TerminalID] = title
			}
		}
		conversations = append(conversations, Conversation{
			Title: title, SessionID: session.ID, TerminalID: session.TerminalID, StartedAt: service.created(session),
			EndedAt: session.EndedAt, Running: session.EndedAt == nil && service.workspaces.Running(session.TerminalID),
			LastActivityAt: service.lastActivity(session), Pinned: slices.Contains(arrangement.Pinned, session.TerminalID),
			FolderID: arrangement.folderOf(session.TerminalID),
		})
	}
	return conversations, nil
}

// DeleteConversation ends a conversation with a bot and forgets it, with
// the scheduled tasks the bot created in it. It returns how many scheduled
// tasks went away.
func (service *Service) DeleteConversation(botID string, terminalID string) (int, error) {
	bot, err := service.bot(botID)
	if err != nil {
		return 0, err
	}
	if !domain.IsAgentTerminal(bot.TaskID, terminalID) {
		return 0, failures.New(failures.KindInvalidInput, "this conversation belongs to another bot")
	}
	if service.workspaces.Running(terminalID) {
		if err := service.workspaces.Stop(terminalID); err != nil {
			return 0, err
		}
	}
	activities, err := service.Activity(botID)
	if err != nil {
		return 0, err
	}
	removed := 0
	seen := map[string]bool{}
	for _, activity := range activities {
		if activity.TerminalID != terminalID || activity.ScheduleID == "" || seen[activity.ScheduleID] {
			continue
		}
		seen[activity.ScheduleID] = true
		// A scheduled task the bot already deleted is gone anyway.
		if service.schedules.Delete(activity.ScheduleID) == nil {
			removed++
		}
	}
	sessions, err := service.sessions.List(bot.TaskID)
	if err != nil {
		return removed, err
	}
	for _, session := range sessions {
		if session.TerminalID == terminalID {
			if err := service.sessions.Delete(session.ID); err != nil {
				return removed, err
			}
		}
	}
	service.setTitle(botID, terminalID, "")
	service.forgetConversations(botID, map[string]bool{})
	activity := Activity{Kind: ActivityConversation, Action: "conversation deleted"}
	if removed > 0 {
		activity.Detail = fmt.Sprintf("%d scheduled tasks removed", removed)
	}
	_ = Record(service, botID, activity)
	return removed, nil
}

// StartConversation opens a new conversation with a bot, which starts from
// the prompt when there is one, and returns its terminal.
func (service *Service) StartConversation(botID string, prompt string) (string, error) {
	return StartTitled(service, botID, prompt, prompt)
}

// ResumeConversation runs the agent of an earlier conversation again, in
// its own terminal, and returns that terminal. The agent goes on with the
// prompt when there is one.
func (service *Service) ResumeConversation(botID string, sessionID string, prompt string) (string, error) {
	if sessionID == "" {
		return "", failures.New(failures.KindInvalidInput, "choose the conversation to resume")
	}
	return service.start(botID, sessionID, prompt)
}

func (service *Service) start(botID string, sessionID string, prompt string) (string, error) {
	bot, err := service.bot(botID)
	if err != nil {
		return "", err
	}
	if err := service.refreshInstructions(bot); err != nil {
		return "", err
	}
	// The folder is Overdrive's own: the agent may ask anyway when this fails.
	_ = service.trust.Trust(bot.ProviderIdentifier, bot.Folder)
	terminalID := domain.NewAgentTerminalID(bot.TaskID)
	if sessionID != "" {
		sessions, err := service.sessions.List(bot.TaskID)
		if err != nil {
			return "", err
		}
		found := false
		for _, session := range sessions {
			if session.ID == sessionID {
				terminalID, found = session.TerminalID, true
			}
		}
		if !found {
			return "", failures.New(failures.KindNotFound, "this conversation belongs to another bot")
		}
		if service.workspaces.Running(terminalID) {
			if prompt != "" {
				// Nothing starts here to take the message: say so rather than lose it.
				return "", failures.New(failures.KindConflict, "this conversation already runs: send the message again")
			}
			return terminalID, nil
		}
	}
	err = service.workspaces.StartAgent(AgentStart{
		TaskID: bot.TaskID, TerminalID: terminalID, ProviderIdentifier: bot.ProviderIdentifier,
		Prompt: prompt, SessionID: sessionID,
	})
	return terminalID, err
}

// bot reads a bot with its workspace.
func (service *Service) bot(botID string) (Bot, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bot, err := service.store.read(botID)
	if err != nil {
		return Bot{}, failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	return service.attach(bot)
}

// attach registers the folder of a bot as a hidden project, when it is not
// yet or no longer, and finds the workspace its agents run in.
func (service *Service) attach(bot Bot) (Bot, error) {
	if bot.ProjectID != "" {
		if task, err := service.workspaces.Ensure(bot.ProjectID, bot.Name); err == nil {
			bot.TaskID = task.ID
			return bot, nil
		}
	}
	project, err := service.projects.AddHidden(bot.Folder)
	if err != nil {
		return bot, err
	}
	// A folder inside a git repository would register the repository.
	if filepath.Clean(project.Path) != filepath.Clean(resolved(bot.Folder)) {
		return bot, failures.New(failures.KindConflict, "the folder of the bots lies inside a git repository")
	}
	bot.ProjectID = project.ID
	if err := service.store.write(bot); err != nil {
		return bot, err
	}
	task, err := service.workspaces.Ensure(project.ID, bot.Name)
	if err != nil {
		return bot, err
	}
	bot.TaskID = task.ID
	return bot, nil
}

// refreshInstructions writes the instructions of a bot again, so its agent
// starts with its latest soul and knows the latest bots.
func (service *Service) refreshInstructions(bot Bot) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	soul, err := service.store.soul(bot.ID)
	if err != nil {
		return err
	}
	bots, err := service.store.list()
	if err != nil {
		return err
	}
	peers := []peer{}
	for _, other := range bots {
		if other.ID != bot.ID {
			otherSoul, _ := service.store.soul(other.ID)
			peers = append(peers, peer{name: other.Name, soul: otherSoul})
		}
	}
	return writeInstructions(bot, soul, peers)
}

func (service *Service) checkNameFree(name string, exceptID string) error {
	bots, err := service.store.list()
	if err != nil {
		return err
	}
	for _, other := range bots {
		if other.ID != exceptID && strings.EqualFold(other.Name, name) {
			return failures.New(failures.KindConflict, "another bot is named "+name)
		}
	}
	return nil
}

// resolved follows the links of a path, as the projects register folders.
func resolved(path string) string {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		return target
	}
	return path
}

// FindByName returns the bot of a name, the case aside.
func FindByName(service *Service, name string) (Bot, error) {
	service.mutex.Lock()
	bots, err := service.store.list()
	service.mutex.Unlock()
	if err != nil {
		return Bot{}, err
	}
	for _, bot := range bots {
		if strings.EqualFold(bot.Name, strings.TrimSpace(name)) {
			return service.bot(bot.ID)
		}
	}
	return Bot{}, failures.New(failures.KindNotFound, "no bot is named "+name)
}

// OfTask returns the bot whose workspace is the task, if any.
func OfTask(service *Service, taskID string) (Bot, bool) {
	bots, err := service.List()
	if err != nil {
		return Bot{}, false
	}
	for _, bot := range bots {
		if bot.TaskID == taskID && taskID != "" {
			return bot, true
		}
	}
	return Bot{}, false
}

// SettingsOfProject returns the settings of the bot whose folder is the
// project, if any: the orchestrator starts its agents with them.
func SettingsOfProject(service *Service, projectID string) (AgentSettings, bool) {
	bot, found := OfProject(service, projectID)
	return bot.AgentSettings, found
}

// OfProject returns the bot whose folder is the project, if any.
func OfProject(service *Service, projectID string) (Bot, bool) {
	service.mutex.Lock()
	bots, err := service.store.list()
	service.mutex.Unlock()
	if err != nil {
		return Bot{}, false
	}
	for _, bot := range bots {
		if bot.ProjectID == projectID && projectID != "" {
			return bot, true
		}
	}
	return Bot{}, false
}
