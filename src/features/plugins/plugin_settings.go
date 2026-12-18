package plugins

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// settingValuesKeyPrefix starts the setting holding the values the user gave
// to the settings of a plugin.
const settingValuesKeyPrefix = "plugins.settings."

// SettingType is the kind of value a setting of a plugin holds.
type SettingType string

// The types of settings.
const (
	SettingTypeText    SettingType = "text"
	SettingTypeNumber  SettingType = "number"
	SettingTypeBoolean SettingType = "boolean"
	SettingTypeChoice  SettingType = "choice"
)

// SettingDefinition is a setting of a plugin, changed by the user in
// Settings → Plugins and read by the code of the plugin.
type SettingDefinition struct {
	Identifier  string      `json:"identifier"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Type        SettingType `json:"type"`
	// Default is the value until the user gives one.
	Default any `json:"default"`
	// Choices are the values a choice setting may take.
	Choices []SettingChoice `json:"choices"`
}

// SettingChoice is a value a choice setting may take.
type SettingChoice struct {
	Value string `json:"value"`
	Title string `json:"title"`
}

func (definition SettingDefinition) validate() error {
	if !identifierPattern.MatchString(definition.Identifier) || strings.TrimSpace(definition.Title) == "" {
		return fmt.Errorf("every setting needs an identifier made of letters, digits, dots, dashes and underscores, and a title")
	}
	switch definition.Type {
	case SettingTypeText, SettingTypeNumber, SettingTypeBoolean:
	case SettingTypeChoice:
		if len(definition.Choices) == 0 {
			return fmt.Errorf("setting %s: a choice needs choices", definition.Identifier)
		}
	default:
		return fmt.Errorf("setting %s: the type must be text, number, boolean or choice", definition.Identifier)
	}
	if definition.Default != nil {
		if _, err := definition.check(definition.Default); err != nil {
			return fmt.Errorf("setting %s: the default %w", definition.Identifier, err)
		}
	}
	return nil
}

// check returns a value of the type of the setting, or why it is not one.
func (definition SettingDefinition) check(value any) (any, error) {
	switch definition.Type {
	case SettingTypeText:
		if text, isText := value.(string); isText {
			return text, nil
		}
		return nil, fmt.Errorf("must be text")
	case SettingTypeNumber:
		if number, isNumber := value.(float64); isNumber {
			return number, nil
		}
		return nil, fmt.Errorf("must be a number")
	case SettingTypeBoolean:
		if flag, isBoolean := value.(bool); isBoolean {
			return flag, nil
		}
		return nil, fmt.Errorf("must be true or false")
	case SettingTypeChoice:
		if text, isText := value.(string); isText {
			for _, choice := range definition.Choices {
				if choice.Value == text {
					return text, nil
				}
			}
		}
		return nil, fmt.Errorf("must be one of the choices")
	}
	return nil, fmt.Errorf("has an unknown type")
}

// emptyValue is the value of a setting without default nor value.
func (definition SettingDefinition) emptyValue() any {
	switch definition.Type {
	case SettingTypeNumber:
		return float64(0)
	case SettingTypeBoolean:
		return false
	case SettingTypeChoice:
		return definition.Choices[0].Value
	}
	return ""
}

// SettingValues returns the value of each setting of a plugin: the one the
// user gave, else the default.
func (service *Service) SettingValues(pluginIdentifier string) (map[string]any, error) {
	definitions, err := service.settingDefinitions(pluginIdentifier)
	if err != nil {
		return nil, err
	}
	saved := service.savedSettingValues(pluginIdentifier)
	values := map[string]any{}
	for _, definition := range definitions {
		value, given := saved[definition.Identifier]
		if checked, err := definition.check(value); given && err == nil {
			values[definition.Identifier] = checked
		} else if definition.Default != nil {
			values[definition.Identifier] = definition.Default
		} else {
			values[definition.Identifier] = definition.emptyValue()
		}
	}
	return values, nil
}

// SaveSettingValues keeps the values the user gave to the settings of a
// plugin, and tells its code.
func (service *Service) SaveSettingValues(pluginIdentifier string, values map[string]any) error {
	definitions, err := service.settingDefinitions(pluginIdentifier)
	if err != nil {
		return err
	}
	kept := map[string]any{}
	for _, definition := range definitions {
		value, given := values[definition.Identifier]
		if !given {
			continue
		}
		checked, err := definition.check(value)
		if err != nil {
			return failures.New(failures.KindInvalidInput, fmt.Sprintf("%s %s", definition.Title, err))
		}
		kept[definition.Identifier] = checked
	}
	encoded, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	if err := service.settings.Set(settingValuesKeyPrefix+pluginIdentifier, string(encoded)); err != nil {
		return err
	}
	service.publisher.Publish(domain.EventPluginSettingsChanged, domain.PluginSettingsChangedEvent{PluginIdentifier: pluginIdentifier})
	return nil
}

func (service *Service) settingDefinitions(pluginIdentifier string) ([]SettingDefinition, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	plugin, found := service.plugins[pluginIdentifier]
	if !found {
		return nil, failures.New(failures.KindNotFound, "no plugin "+pluginIdentifier+" is installed")
	}
	return plugin.manifest.Contributes.Settings, nil
}

func (service *Service) savedSettingValues(pluginIdentifier string) map[string]any {
	values := map[string]any{}
	content, found, err := service.settings.Get(settingValuesKeyPrefix + pluginIdentifier)
	if err != nil || !found {
		return values
	}
	_ = json.Unmarshal([]byte(content), &values)
	return values
}

func getSettings(_ context.Context, service *Service, plugin loadedPlugin, _ json.RawMessage) (any, error) {
	return service.SettingValues(plugin.manifest.Identifier)
}
