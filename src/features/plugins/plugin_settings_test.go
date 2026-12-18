package plugins

import (
	"encoding/json"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const settingsPluginManifest = `{"apiVersion":2,"identifier":"timesheet","name":"Timesheet","main":"main.js",
	"contributes":{"settings":[
		{"identifier":"address","title":"Address","type":"text","default":"https://erp.example.com"},
		{"identifier":"hours","title":"Hours a day","type":"number","default":7},
		{"identifier":"send","title":"Send","type":"boolean"},
		{"identifier":"step","title":"Step","type":"choice","choices":[{"value":"hour","title":"Hour"},{"value":"half-day","title":"Half day"}]}
	]}}`

func settingsPluginService(t *testing.T, publisher recordingPublisher) *Service {
	t.Helper()
	root := t.TempDir()
	writePlugin(t, root, "timesheet", map[string]string{ManifestFileName: settingsPluginManifest, "main.js": `overdrive.ready();`})
	sinks := &recordingSinks{themes: map[string][]domain.Theme{}, agents: map[string][]domain.CustomAgentDefinition{}, profiles: map[string][]domain.ContextProfile{}}
	service := NewService(root, Sinks{Themes: sinks, Agents: sinks, Profiles: sinks}, memorySettings{permissionsSettingKey: `{}`}, publisher, Workspace{})
	service.Reload()
	if _, err := service.SetPermissions("timesheet", map[Permission]Access{PermissionBackground: AccessAllow}); err != nil {
		t.Fatal(err)
	}
	return service
}

func TestThePluginReadsTheSettingsTheUserGave(t *testing.T) {
	publisher := recordingPublisher{events: make(chan string, 16)}
	service := settingsPluginService(t, publisher)

	values, err := service.SettingValues("timesheet")
	if err != nil {
		t.Fatal(err)
	}
	if values["address"] != "https://erp.example.com" || values["hours"] != float64(7) || values["send"] != false || values["step"] != "hour" {
		t.Fatalf("defaults = %v", values)
	}

	if err := service.SaveSettingValues("timesheet", map[string]any{"hours": "seven"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("a number setting took text: %v", err)
	}
	if err := service.SaveSettingValues("timesheet", map[string]any{"step": "week"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("a choice took another value: %v", err)
	}
	if err := service.SaveSettingValues("timesheet", map[string]any{"hours": float64(8), "step": "half-day", "unknown": 1}); err != nil {
		t.Fatal(err)
	}
	for event := range publisher.events {
		if event == domain.EventPluginSettingsChanged {
			break
		}
	}

	result, err := service.Call("timesheet", "settings.get", "")
	if err != nil {
		t.Fatal(err)
	}
	var read map[string]any
	if err := json.Unmarshal([]byte(result), &read); err != nil {
		t.Fatal(err)
	}
	if read["hours"] != float64(8) || read["step"] != "half-day" || read["address"] != "https://erp.example.com" || read["unknown"] != nil {
		t.Fatalf("settings.get = %v", read)
	}
	if descriptions := service.List(); len(descriptions) != 1 || len(descriptions[0].Settings) != 4 {
		t.Fatalf("the description must carry the settings: %+v", descriptions)
	}
}

func TestReadManifestRefusesAnInvalidSetting(t *testing.T) {
	for name, setting := range map[string]string{
		"no title":           `{"identifier":"a","type":"text"}`,
		"unknown type":       `{"identifier":"a","title":"A","type":"date"}`,
		"choice without any": `{"identifier":"a","title":"A","type":"choice"}`,
		"wrong default":      `{"identifier":"a","title":"A","type":"number","default":"7"}`,
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			writePlugin(t, directory, "broken", map[string]string{
				ManifestFileName: `{"apiVersion":2,"identifier":"broken","name":"Broken","contributes":{"settings":[` + setting + `]}}`,
			})
			if _, err := readManifest(directory + "/broken"); err == nil {
				t.Fatal("the setting was accepted")
			}
		})
	}
}
