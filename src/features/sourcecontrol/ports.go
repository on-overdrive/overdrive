package sourcecontrol

// SettingsStore keeps the preferences of source control, such as how often
// the remotes are fetched.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}
