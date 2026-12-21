package app

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"

	"github.com/overdrive-app/overdrive/src/features/updates"
)

// updateRepository publishes the releases the application updates from.
const updateRepository = "on-overdrive/overdrive"

// configureUpdates connects the update service to the Wails updater and the
// GitHub releases of the project. The updater runs without its own window:
// the application asks before installing, shows the progress itself and
// restarts only when the user says so, without cutting a session.
func configureUpdates(instance *application.App, service *updates.Service) error {
	provider, err := updates.NewGitHubProvider(updateRepository, func() time.Duration {
		return updates.MinimumAgeOf(service)
	}, service.Channel, func() string {
		return updates.ChosenVersionOf(service)
	})
	if err != nil {
		return fmt.Errorf("configure update provider: %w", err)
	}

	if err := instance.Updater.Init(updater.Config{
		CurrentVersion: updates.Version,
		Providers:      []updater.Provider{provider},
		Window:         updater.WindowNone,
	}); err != nil {
		return fmt.Errorf("configure updater: %w", err)
	}

	updates.Use(service, instance.Updater, updates.GitHubChangelog{Repository: updateRepository})
	updates.UseVersions(service, provider)
	return nil
}
