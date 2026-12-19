package bots

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	configurationFileName = "bot.yaml"
	soulFileName          = "soul.md"
	memoryDirectoryName   = "memory"
	folderMode            = 0o700
	fileMode              = 0o600
	// maximumSoulLength bounds the soul.md written from the interface.
	maximumSoulLength = 200 * 1024
)

// configuration is the bot.yaml file of a bot.
type configuration struct {
	Name               string     `yaml:"name"`
	ProviderIdentifier string     `yaml:"agent"`
	Avatar             Avatar     `yaml:"avatar"`
	ProjectID          string     `yaml:"projectId"`
	CreatedAt          time.Time  `yaml:"createdAt"`
	Reactions          []Reaction `yaml:"reactions,omitempty"`
	AgentSettings      `yaml:",inline"`
	// SoulOwned tells that the user removed the marks of the temperament from
	// soul.md: Overdrive no longer writes in it.
	SoulOwned bool `yaml:"soulOwned,omitempty"`
	Pinned    bool `yaml:"pinned,omitempty"`
	Order     int  `yaml:"order,omitempty"`
}

// store reads and writes the folders of the bots, one per bot, named after
// its identifier.
type store struct {
	directory string
}

func (store store) folderOf(botID string) string {
	return filepath.Join(store.directory, botID)
}

func (store store) list() ([]Bot, error) {
	entries, err := os.ReadDir(store.directory)
	if errors.Is(err, os.ErrNotExist) {
		return []Bot{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the bots: %w", err)
	}
	bots := []Bot{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// A folder without a readable bot.yaml is not a bot.
		if bot, err := store.read(entry.Name()); err == nil {
			bots = append(bots, bot)
		}
	}
	// Pinned bots first, then the order the user set; bots saved before there
	// was one go by their creation.
	sort.SliceStable(bots, func(first, second int) bool {
		a, b := bots[first], bots[second]
		switch {
		case a.Pinned != b.Pinned:
			return a.Pinned
		case a.Order != b.Order:
			return a.Order < b.Order
		default:
			return a.CreatedAt.Before(b.CreatedAt)
		}
	})
	return bots, nil
}

func (store store) readConfiguration(botID string) (configuration, error) {
	content, err := os.ReadFile(filepath.Join(store.folderOf(botID), configurationFileName))
	if err != nil {
		return configuration{}, fmt.Errorf("reading the bot: %w", err)
	}
	var saved configuration
	if err := yaml.Unmarshal(content, &saved); err != nil {
		return configuration{}, fmt.Errorf("reading the bot: %w", err)
	}
	return saved, nil
}

func (store store) writeConfiguration(botID string, saved configuration) error {
	content, err := yaml.Marshal(saved)
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(store.folderOf(botID), configurationFileName), string(content))
}

func (store store) read(botID string) (Bot, error) {
	folder := store.folderOf(botID)
	saved, err := store.readConfiguration(botID)
	if err != nil {
		return Bot{}, err
	}
	return Bot{
		ID: botID, Name: saved.Name, ProviderIdentifier: saved.ProviderIdentifier, Avatar: saved.Avatar,
		Folder: folder, ProjectID: saved.ProjectID, CreatedAt: saved.CreatedAt, AgentSettings: saved.AgentSettings.normalized(),
		HasImage: imageFile(folder) != "", Pinned: saved.Pinned, Order: saved.Order,
	}, nil
}

// write saves what the bot holds, keeping its reactions.
func (store store) write(bot Bot) error {
	if err := os.MkdirAll(filepath.Join(bot.Folder, memoryDirectoryName), folderMode); err != nil {
		return fmt.Errorf("creating the folder of the bot: %w", err)
	}
	saved, _ := store.readConfiguration(bot.ID)
	saved.Name, saved.ProviderIdentifier, saved.Avatar = bot.Name, bot.ProviderIdentifier, bot.Avatar
	saved.ProjectID, saved.CreatedAt, saved.AgentSettings = bot.ProjectID, bot.CreatedAt, bot.AgentSettings
	saved.Pinned, saved.Order = bot.Pinned, bot.Order
	return store.writeConfiguration(bot.ID, saved)
}

func (store store) soul(botID string) (string, error) {
	content, err := os.ReadFile(filepath.Join(store.folderOf(botID), soulFileName))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(content), err
}

func (store store) writeSoul(botID string, soul string) error {
	return writeFile(filepath.Join(store.folderOf(botID), soulFileName), soul)
}

func writeFile(path string, content string) error {
	if err := os.WriteFile(path, []byte(content), fileMode); err != nil {
		return fmt.Errorf("writing %s: %w", filepath.Base(path), err)
	}
	return nil
}
