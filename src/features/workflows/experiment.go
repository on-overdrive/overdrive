package workflows

// enabledSettingKey turns the factory on; it is an experiment, off by default.
const enabledSettingKey = "experimental.factory"

// Settings keeps whether the factory is on.
type Settings interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// IsEnabled reports whether the settings turn the factory on. Off, tasks have
// no stage: nothing moves them, and their agents hear nothing of workflows.
func IsEnabled(settings Settings) bool {
	value, found, err := settings.Get(enabledSettingKey)
	return err == nil && found && value == "true"
}

// Enabled reports whether the factory is on.
func (service *Service) Enabled() bool {
	return IsEnabled(service.settings)
}

// SetEnabled turns the factory on or off. The workflows and the stages of the
// tasks are kept.
func (service *Service) SetEnabled(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return service.settings.Set(enabledSettingKey, value)
}
