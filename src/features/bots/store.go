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
)

// configuration is the bot.yaml file of a bot.
type configuration struct {
	Name               string    `yaml:"name"`
	ProviderIdentifier string    `yaml:"agent"`
	Avatar             Avatar    `yaml:"avatar"`
	ProjectID          string    `yaml:"projectId"`
	CreatedAt          time.Time `yaml:"createdAt"`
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
	sort.Slice(bots, func(first, second int) bool { return bots[first].CreatedAt.Before(bots[second].CreatedAt) })
	return bots, nil
}

func (store store) read(botID string) (Bot, error) {
	folder := store.folderOf(botID)
	content, err := os.ReadFile(filepath.Join(folder, configurationFileName))
	if err != nil {
		return Bot{}, fmt.Errorf("reading the bot: %w", err)
	}
	var saved configuration
	if err := yaml.Unmarshal(content, &saved); err != nil {
		return Bot{}, fmt.Errorf("reading the bot: %w", err)
	}
	return Bot{
		ID: botID, Name: saved.Name, ProviderIdentifier: saved.ProviderIdentifier, Avatar: saved.Avatar,
		Folder: folder, ProjectID: saved.ProjectID, CreatedAt: saved.CreatedAt,
	}, nil
}

func (store store) write(bot Bot) error {
	if err := os.MkdirAll(filepath.Join(bot.Folder, memoryDirectoryName), folderMode); err != nil {
		return fmt.Errorf("creating the folder of the bot: %w", err)
	}
	content, err := yaml.Marshal(configuration{
		Name: bot.Name, ProviderIdentifier: bot.ProviderIdentifier, Avatar: bot.Avatar,
		ProjectID: bot.ProjectID, CreatedAt: bot.CreatedAt,
	})
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(bot.Folder, configurationFileName), string(content))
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
