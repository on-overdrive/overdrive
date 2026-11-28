package jira

// SettingsStore keeps the site and the email of the connection.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// SecretStore keeps the API token out of the database.
type SecretStore interface {
	Get(name string) (string, bool, error)
	Set(name string, value string) error
	Delete(name string) error
}
