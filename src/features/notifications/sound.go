package notifications

import (
	"slices"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Moments a sound can be chosen for.
const (
	momentQuestion    = "question"
	momentFinished    = "finished"
	momentFailure     = "failure"
	momentScript      = "script"
	momentSSH         = "ssh"
	momentBuildPassed = "buildPassed"
	momentBuildFailed = "buildFailed"
	momentPullRequest = "pullRequest"
	momentMerged      = "merged"
	momentUsage       = "usage"
)

// soundMoments are the moments a sound can be chosen for.
var soundMoments = []string{
	momentQuestion, momentFinished, momentFailure, momentScript, momentSSH,
	momentBuildPassed, momentBuildFailed, momentPullRequest, momentMerged, momentUsage,
}

// inheritedMoments play, until a sound is chosen for them, the sound of the
// moment they used to share.
var inheritedMoments = map[string]string{
	momentScript:      momentFailure,
	momentSSH:         momentQuestion,
	momentBuildPassed: momentFinished,
	momentBuildFailed: momentFailure,
	momentMerged:      momentFinished,
	momentUsage:       momentFailure,
}

const (
	soundSettingKeyPrefix = "notifications.sound."
	// systemSound leaves the system play its own sound; noSound plays none.
	systemSound = "system"
	noSound     = "none"
)

// bundledSounds are the sounds the interface ships, played by it since the
// systems cannot play the files of an application alike.
var bundledSounds = []string{"deep-chime", "chime", "bright", "beep", "success", "warning"}

// Sounds are the sounds chosen for each moment: "system", "none", the name
// of a bundled sound or an imported one, such as "custom:ding.mp3".
type Sounds struct {
	Question    string `json:"question"`
	Finished    string `json:"finished"`
	Failure     string `json:"failure"`
	Script      string `json:"script"`
	SSH         string `json:"ssh"`
	BuildPassed string `json:"buildPassed"`
	BuildFailed string `json:"buildFailed"`
	PullRequest string `json:"pullRequest"`
	Merged      string `json:"merged"`
	Usage       string `json:"usage"`
}

// Sounds returns the chosen sounds.
func (notifier *Notifier) Sounds() Sounds {
	return Sounds{
		Question:    notifier.soundOf(momentQuestion),
		Finished:    notifier.soundOf(momentFinished),
		Failure:     notifier.soundOf(momentFailure),
		Script:      notifier.soundOf(momentScript),
		SSH:         notifier.soundOf(momentSSH),
		BuildPassed: notifier.soundOf(momentBuildPassed),
		BuildFailed: notifier.soundOf(momentBuildFailed),
		PullRequest: notifier.soundOf(momentPullRequest),
		Merged:      notifier.soundOf(momentMerged),
		Usage:       notifier.soundOf(momentUsage),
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
		if inherited, inherits := inheritedMoments[moment]; inherits {
			return notifier.soundOf(inherited)
		}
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
	lifetime := time.Duration(0)
	if notifier.inFront() {
		lifetime = inFrontDelay
	}
	taskID, _ := options.Data[notificationTaskData].(string)
	notifier.shown.add(native, options.ID, taskID, lifetime)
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
