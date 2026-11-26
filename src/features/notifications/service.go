package notifications

// Service lets the frontend tell what the user looks at and change the
// notification preference.
type Service struct {
	notifier *Notifier
}

// NewService returns the notifications service.
func NewService(notifier *Notifier) *Service {
	return &Service{notifier: notifier}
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
