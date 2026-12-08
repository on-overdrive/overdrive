package notifications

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

// SetSound chooses the sound of a question, a finished turn or a failure.
func (service *Service) SetSound(moment string, sound string) error {
	return service.notifier.SetSound(moment, sound)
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
