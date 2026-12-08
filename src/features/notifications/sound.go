package notifications

import (
	"slices"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Moments a sound can be chosen for.
const (
	momentQuestion = "question"
	momentFinished = "finished"
	momentFailure  = "failure"
)

// soundMoments are the moments a sound can be chosen for.
var soundMoments = []string{momentQuestion, momentFinished, momentFailure}

const (
	soundSettingKeyPrefix = "notifications.sound."
	// systemSound leaves the system play its own sound; noSound plays none.
	systemSound = "system"
	noSound     = "none"
)

// bundledSounds are the sounds the interface ships, played by it since the
// systems cannot play the files of an application alike.
var bundledSounds = []string{"deep-chime", "chime", "bright", "beep"}

// Sounds are the sounds chosen for each moment: "system", "none", the name
// of a bundled sound or an imported one, such as "custom:ding.mp3".
type Sounds struct {
	Question string `json:"question"`
	Finished string `json:"finished"`
	Failure  string `json:"failure"`
}

// Sounds returns the chosen sounds.
func (notifier *Notifier) Sounds() Sounds {
	return Sounds{
		Question: notifier.soundOf(momentQuestion),
		Finished: notifier.soundOf(momentFinished),
		Failure:  notifier.soundOf(momentFailure),
	}
}

// SetSound chooses the sound of a moment.
func (notifier *Notifier) SetSound(moment string, sound string) error {
	if !slices.Contains(soundMoments, moment) {
		return failures.New(failures.KindInvalidInput, "unknown notification")
	}
	if sound != systemSound && sound != noSound && !slices.Contains(bundledSounds, sound) && !notifier.isCustomSound(sound) {
		return failures.New(failures.KindInvalidInput, "unknown sound")
	}
	return notifier.settings.Set(soundSettingKeyPrefix+moment, sound)
}

func (notifier *Notifier) soundOf(moment string) string {
	value, found, err := notifier.settings.Get(soundSettingKeyPrefix + moment)
	if err != nil || !found {
		return systemSound
	}
	return value
}

// sendWithSound shows a notification with the sound of its moment: the
// system stays silent when the interface plays a bundled or imported one.
func (notifier *Notifier) sendWithSound(native *notifications.NotificationService, moment string, options notifications.NotificationOptions) {
	sound := notifier.soundOf(moment)
	if sound != systemSound {
		options.Sound = &notifications.NotificationSound{Silent: true}
	}
	send(native, options)
	if slices.Contains(bundledSounds, sound) || notifier.isCustomSound(sound) {
		notifier.publisher.Publish(domain.EventNotificationSound, domain.NotificationSoundEvent{Sound: sound})
	}
}

func momentOf(status domain.TaskStatus) string {
	switch status {
	case domain.TaskStatusWaitingForInput:
		return momentQuestion
	case domain.TaskStatusFailed:
		return momentFailure
	default:
		return momentFinished
	}
}
