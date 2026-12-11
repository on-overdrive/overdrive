package bots

// enabledSettingKey turns the bots on; they are an experiment, off by default.
const enabledSettingKey = "experimental.bots"

// Settings keeps whether the bots are on.
type Settings interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// Enabled reports whether the bots are on. Off, they show nowhere and nothing
// wakes them.
func (service *Service) Enabled() bool {
	if service.settings == nil {
		return false
	}
	value, found, err := service.settings.Get(enabledSettingKey)
	return err == nil && found && value == "true"
}

// SetEnabled turns the bots on or off.
func (service *Service) SetEnabled(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return service.settings.Set(enabledSettingKey, value)
}
