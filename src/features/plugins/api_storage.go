package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// storageSettingKeyPrefix starts the setting holding the storage of a plugin.
const storageSettingKeyPrefix = "plugins.storage."

// maximumStorageSize bounds what a plugin may keep, all keys together.
const maximumStorageSize = 1024 * 1024

type storageKey struct {
	Key string `json:"key"`
}

type storageEntry struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

// storageOf reads the values a plugin keeps, by key.
func (service *Service) storageOf(pluginIdentifier string) map[string]json.RawMessage {
	values := map[string]json.RawMessage{}
	content, found, err := service.settings.Get(storageSettingKeyPrefix + pluginIdentifier)
	if err != nil || !found {
		return values
	}
	_ = json.Unmarshal([]byte(content), &values)
	return values
}

func (service *Service) saveStorage(pluginIdentifier string, values map[string]json.RawMessage) error {
	encoded, err := json.Marshal(values)
	if err != nil {
		return fmt.Errorf("encoding the plugin storage: %w", err)
	}
	if len(encoded) > maximumStorageSize {
		return failures.New(failures.KindInvalidInput, fmt.Sprintf("a plugin may keep at most %d KiB", maximumStorageSize/1024))
	}
	return service.settings.Set(storageSettingKeyPrefix+pluginIdentifier, string(encoded))
}

// forgetPlugin removes the decisions, the verification, the settings and the
// storage of a plugin.
func (service *Service) forgetPlugin(identifier string) error {
	service.mutex.Lock()
	saved, _, err := service.loadDecisions()
	if err == nil {
		saved.forget(identifier)
		err = service.saveDecisions(saved)
	}
	service.mutex.Unlock()
	if err != nil {
		return err
	}
	if err := service.saveVerifiedCommit(identifier, ""); err != nil {
		return err
	}
	if err := service.settings.Set(settingValuesKeyPrefix+identifier, "{}"); err != nil {
		return err
	}
	service.storageMutex.Lock()
	defer service.storageMutex.Unlock()
	return service.saveStorage(identifier, map[string]json.RawMessage{})
}

func readStorageKey(raw json.RawMessage) (string, error) {
	parameters, err := decodeParameters[storageKey](raw)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(parameters.Key) == "" {
		return "", failures.New(failures.KindInvalidInput, "a storage key cannot be empty")
	}
	return parameters.Key, nil
}

func storageGet(_ context.Context, service *Service, plugin loadedPlugin, raw json.RawMessage) (any, error) {
	key, err := readStorageKey(raw)
	if err != nil {
		return nil, err
	}
	value, found := service.storageOf(plugin.manifest.Identifier)[key]
	if !found {
		return nil, nil
	}
	return value, nil
}

func storageSet(_ context.Context, service *Service, plugin loadedPlugin, raw json.RawMessage) (any, error) {
	entry, err := decodeParameters[storageEntry](raw)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(entry.Key) == "" {
		return nil, failures.New(failures.KindInvalidInput, "a storage key cannot be empty")
	}
	service.storageMutex.Lock()
	defer service.storageMutex.Unlock()
	values := service.storageOf(plugin.manifest.Identifier)
	if len(entry.Value) == 0 {
		entry.Value = json.RawMessage("null")
	}
	values[entry.Key] = entry.Value
	return nil, service.saveStorage(plugin.manifest.Identifier, values)
}

func storageDelete(_ context.Context, service *Service, plugin loadedPlugin, raw json.RawMessage) (any, error) {
	key, err := readStorageKey(raw)
	if err != nil {
		return nil, err
	}
	service.storageMutex.Lock()
	defer service.storageMutex.Unlock()
	values := service.storageOf(plugin.manifest.Identifier)
	delete(values, key)
	return nil, service.saveStorage(plugin.manifest.Identifier, values)
}

func storageKeys(_ context.Context, service *Service, plugin loadedPlugin, _ json.RawMessage) (any, error) {
	keys := []string{}
	for key := range service.storageOf(plugin.manifest.Identifier) {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys, nil
}
