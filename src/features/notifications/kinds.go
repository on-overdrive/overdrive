package notifications

import (
	"slices"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// kindSettingKeyPrefix starts the setting that turns a kind of notification
// off; every kind is on by default.
const kindSettingKeyPrefix = "notifications.kind."

// notificationKinds are the kinds the user can turn on or off one by one.
var notificationKinds = []string{
	EntryKindQuestion,
	EntryKindFinished,
	EntryKindFailure,
	EntryKindSSH,
	EntryKindScript,
	EntryKindBuild,
	EntryKindPullRequest,
	EntryKindMerged,
	EntryKindUsage,
}

// Kinds reports, for each kind of notification, whether it is on.
func (notifier *Notifier) Kinds() map[string]bool {
	kinds := make(map[string]bool, len(notificationKinds))
	for _, kind := range notificationKinds {
		kinds[kind] = notifier.kindEnabled(kind)
	}
	return kinds
}

// SetKindEnabled turns one kind of notification on or off. A kind that is
// off is neither shown, nor played, nor kept in the history.
func (notifier *Notifier) SetKindEnabled(kind string, enabled bool) error {
	if !slices.Contains(notificationKinds, kind) {
		return failures.New(failures.KindInvalidInput, "unknown notification")
	}
	value := "false"
	if enabled {
		value = "true"
	}
	if err := notifier.settings.Set(kindSettingKeyPrefix+kind, value); err != nil {
		return err
	}
	notifier.refreshBadge()
	return nil
}

func (notifier *Notifier) kindEnabled(kind string) bool {
	value, found, err := notifier.settings.Get(kindSettingKeyPrefix + kind)
	return err != nil || !found || value != "false"
}
