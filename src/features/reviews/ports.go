package reviews

// SettingsStore keeps the addresses of the services and the Jenkins jobs.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// SecretStore keeps the tokens out of the database.
type SecretStore interface {
	Get(name string) (string, bool, error)
	Set(name string, value string) error
	Delete(name string) error
}
