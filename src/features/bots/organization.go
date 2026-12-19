package bots

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// organizationFileName keeps how the user arranged the conversations of a
	// bot: which are pinned, and the folders they sit in.
	organizationFileName = "organization.json"
	maximumFolderName    = 40
)

// Folder groups conversations of a bot. Deleting it never deletes them.
type Folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// folderRecord is a folder as kept: its conversations by terminal.
type folderRecord struct {
	Folder
	Conversations []string `json:"conversations"`
}

// organization is how the conversations of a bot are arranged. Folders keep
// the order the user gave them.
type organization struct {
	// Pinned are the pinned conversations by terminal, in the order pinned.
	Pinned  []string       `json:"pinned"`
	Folders []folderRecord `json:"folders"`
}

func (record organization) folderOf(terminalID string) string {
	for _, folder := range record.Folders {
		if slices.Contains(folder.Conversations, terminalID) {
			return folder.ID
		}
	}
	return ""
}

// without forgets conversations that no longer exist, and tells whether any went.
func (record *organization) without(gone func(terminalID string) bool) bool {
	changed := false
	kept := slices.DeleteFunc(slices.Clone(record.Pinned), gone)
	if len(kept) != len(record.Pinned) {
		record.Pinned, changed = kept, true
	}
	for position := range record.Folders {
		kept := slices.DeleteFunc(slices.Clone(record.Folders[position].Conversations), gone)
		if len(kept) != len(record.Folders[position].Conversations) {
			record.Folders[position].Conversations, changed = kept, true
		}
	}
	return changed
}

func (store store) organization(botID string) organization {
	record := organization{}
	if content, err := os.ReadFile(filepath.Join(store.folderOf(botID), organizationFileName)); err == nil {
		_ = json.Unmarshal(content, &record)
	}
	if record.Pinned == nil {
		record.Pinned = []string{}
	}
	if record.Folders == nil {
		record.Folders = []folderRecord{}
	}
	for position := range record.Folders {
		if record.Folders[position].Conversations == nil {
			record.Folders[position].Conversations = []string{}
		}
	}
	return record
}

func (store store) writeOrganization(botID string, record organization) error {
	content, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(store.folderOf(botID), organizationFileName), string(content))
}

// arrange changes how the conversations of a bot are arranged.
func (service *Service) arrange(botID string, change func(record *organization) error) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if _, err := service.store.read(botID); err != nil {
		return failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	record := service.store.organization(botID)
	if err := change(&record); err != nil {
		return err
	}
	return service.store.writeOrganization(botID, record)
}

// ownConversation checks that a conversation belongs to a bot.
func (service *Service) ownConversation(botID string, terminalID string) error {
	bot, err := service.bot(botID)
	if err != nil {
		return err
	}
	if !domain.IsAgentTerminal(bot.TaskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this conversation belongs to another bot")
	}
	return nil
}

// PinConversation pins a conversation, which then shows first, or unpins it.
func (service *Service) PinConversation(botID string, terminalID string, pinned bool) error {
	if err := service.ownConversation(botID, terminalID); err != nil {
		return err
	}
	return service.arrange(botID, func(record *organization) error {
		record.Pinned = slices.DeleteFunc(record.Pinned, func(other string) bool { return other == terminalID })
		if pinned {
			record.Pinned = append(record.Pinned, terminalID)
		}
		return nil
	})
}

// Folders returns the folders of the conversations of a bot, in the order
// the user gave them.
func (service *Service) Folders(botID string) ([]Folder, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if _, err := service.store.read(botID); err != nil {
		return nil, failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	return foldersOf(service.store.organization(botID)), nil
}

func foldersOf(record organization) []Folder {
	folders := make([]Folder, len(record.Folders))
	for position, folder := range record.Folders {
		folders[position] = folder.Folder
	}
	return folders
}

// CreateFolder adds a folder at the end of the folders of a bot.
func (service *Service) CreateFolder(botID string, name string) (Folder, error) {
	name, err := folderName(name)
	if err != nil {
		return Folder{}, err
	}
	folder := Folder{ID: domain.NewIdentifier(), Name: name}
	return folder, service.arrange(botID, func(record *organization) error {
		if folderNamed(*record, name, "") {
			return failures.New(failures.KindConflict, "another folder is named "+name)
		}
		record.Folders = append(record.Folders, folderRecord{Folder: folder, Conversations: []string{}})
		return nil
	})
}

// RenameFolder names a folder.
func (service *Service) RenameFolder(botID string, folderID string, name string) error {
	name, err := folderName(name)
	if err != nil {
		return err
	}
	return service.arrange(botID, func(record *organization) error {
		position, err := findFolder(*record, folderID)
		if err != nil {
			return err
		}
		if folderNamed(*record, name, folderID) {
			return failures.New(failures.KindConflict, "another folder is named "+name)
		}
		record.Folders[position].Name = name
		return nil
	})
}

// DeleteFolder removes a folder. Its conversations go back out of it: none is
// deleted.
func (service *Service) DeleteFolder(botID string, folderID string) error {
	return service.arrange(botID, func(record *organization) error {
		position, err := findFolder(*record, folderID)
		if err != nil {
			return err
		}
		record.Folders = slices.Delete(record.Folders, position, position+1)
		return nil
	})
}

// MoveFolder puts a folder at a position among the folders, from zero.
func (service *Service) MoveFolder(botID string, folderID string, position int) error {
	return service.arrange(botID, func(record *organization) error {
		current, err := findFolder(*record, folderID)
		if err != nil {
			return err
		}
		folder := record.Folders[current]
		others := slices.Delete(slices.Clone(record.Folders), current, current+1)
		record.Folders = slices.Insert(others, min(max(position, 0), len(others)), folder)
		return nil
	})
}

// MoveConversation puts a conversation in a folder; with no folder, it goes
// back out of the folder it was in.
func (service *Service) MoveConversation(botID string, terminalID string, folderID string) error {
	if err := service.ownConversation(botID, terminalID); err != nil {
		return err
	}
	return service.arrange(botID, func(record *organization) error {
		target := -1
		if folderID != "" {
			var err error
			if target, err = findFolder(*record, folderID); err != nil {
				return err
			}
		}
		for position := range record.Folders {
			record.Folders[position].Conversations = slices.DeleteFunc(record.Folders[position].Conversations, func(other string) bool { return other == terminalID })
		}
		if target >= 0 {
			record.Folders[target].Conversations = append(record.Folders[target].Conversations, terminalID)
		}
		return nil
	})
}

// forgetConversations drops from the arrangement the conversations that
// are not among those which exist, so none leaves a ghost.
func (service *Service) forgetConversations(botID string, existing map[string]bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	record := service.store.organization(botID)
	if record.without(func(terminalID string) bool { return !existing[terminalID] }) {
		_ = service.store.writeOrganization(botID, record)
	}
}

func folderName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return "", failures.New(failures.KindInvalidInput, "name the folder")
	case utf8.RuneCountInString(name) > maximumFolderName:
		return "", failures.New(failures.KindInvalidInput, "the name of a folder holds at most 40 characters")
	}
	return name, nil
}

func folderNamed(record organization, name string, except string) bool {
	return slices.ContainsFunc(record.Folders, func(folder folderRecord) bool {
		return folder.ID != except && strings.EqualFold(folder.Name, name)
	})
}

func findFolder(record organization, folderID string) (int, error) {
	position := slices.IndexFunc(record.Folders, func(folder folderRecord) bool { return folder.ID == folderID })
	if position < 0 {
		return 0, failures.New(failures.KindNotFound, "this folder no longer exists")
	}
	return position, nil
}
