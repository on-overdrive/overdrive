package notifications

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Service lets the frontend tell what the user looks at and change the
// notification preference.
type Service struct {
	notifier  *Notifier
	subagents *SubagentTracker
}

// NewService returns the notifications service.
func NewService(notifier *Notifier, subagents *SubagentTracker) *Service {
	return &Service{notifier: notifier, subagents: subagents}
}

// Subagents returns the number of subagents at work, by task.
func (service *Service) Subagents() map[string]int {
	return service.subagents.Counts()
}

// StopSubagent asks a subagent of the agent of a terminal to stop: it does
// before its next action, and the agent goes on without it.
func (service *Service) StopSubagent(taskID string, terminalID string, subagentID string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) || subagentID == "" {
		return failures.New(failures.KindInvalidInput, "this subagent is unknown")
	}
	service.subagents.Stop(terminalID, subagentID)
	return nil
}

// SetAttention records the task on screen and whether the window has the
// focus, so its own notifications are not shown.
func (service *Service) SetAttention(viewedTaskID string, windowFocused bool) {
	service.notifier.SetAttention(viewedTaskID, windowFocused)
}

// Enabled reports whether notifications are on.
func (service *Service) Enabled() bool {
	return service.notifier.Enabled()
}

// SetEnabled turns notifications on or off.
func (service *Service) SetEnabled(enabled bool) error {
	return service.notifier.SetEnabled(enabled)
}

// SystemState reports whether the system lets the notifications through.
func (service *Service) SystemState() SystemState {
	return service.notifier.SystemState()
}

// SendTest shows a test notification.
func (service *Service) SendTest() error {
	return service.notifier.SendTest()
}

// OpenSystemSettings opens the notification settings of the system.
func (service *Service) OpenSystemSettings() error {
	return service.notifier.OpenSystemSettings()
}

// Sounds returns the sound chosen for each moment.
func (service *Service) Sounds() Sounds {
	return service.notifier.Sounds()
}

// SetSound chooses the sound of a kind of notification, such as a question,
// a finished turn or a passing build.
func (service *Service) SetSound(moment string, sound string) error {
	return service.notifier.SetSound(moment, sound)
}

// CustomSounds lists the sounds the user imported.
func (service *Service) CustomSounds() []CustomSound {
	return service.notifier.CustomSounds()
}

// ImportSound copies an audio file the user chose among the sounds.
func (service *Service) ImportSound(path string) (CustomSound, error) {
	return service.notifier.ImportSound(path)
}

// RemoveCustomSound deletes an imported sound.
func (service *Service) RemoveCustomSound(sound string) error {
	return service.notifier.RemoveCustomSound(sound)
}

// CustomSoundData returns an imported sound as a data URL to play.
func (service *Service) CustomSoundData(sound string) (string, error) {
	return service.notifier.CustomSoundData(sound)
}

// Kinds reports, for each kind of notification, whether it is on.
func (service *Service) Kinds() map[string]bool {
	return service.notifier.Kinds()
}

// SetKindEnabled turns one kind of notification on or off.
func (service *Service) SetKindEnabled(kind string, enabled bool) error {
	return service.notifier.SetKindEnabled(kind, enabled)
}

// History returns the notifications kept, newest first.
func (service *Service) History() ([]Entry, error) {
	return service.notifier.History()
}

// MarkRead marks one notification read; an empty identifier marks them all.
func (service *Service) MarkRead(id string) error {
	return service.notifier.MarkRead(id)
}

// ClearHistory forgets every notification.
func (service *Service) ClearHistory() error {
	return service.notifier.ClearHistory()
}
