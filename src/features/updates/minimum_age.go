package updates

import (
	"fmt"
	"slices"
	"strconv"
	"time"
)

// minimumAgeSettingKey stores how many days a release must have been
// published before it is offered.
const minimumAgeSettingKey = "updates.minimumAgeDays"

// minimumAgeChoices are the days a release can be asked to wait: none, a
// day, three days or a week.
var minimumAgeChoices = []int{0, 1, 3, 7}

// MinimumReleaseAge returns the days a release must have been published
// before it is offered; none until the user chooses otherwise.
func (service *Service) MinimumReleaseAge() int {
	service.mutex.RLock()
	settings := service.settings
	service.mutex.RUnlock()

	if settings == nil {
		return 0
	}
	value, found, err := settings.Get(minimumAgeSettingKey)
	if err != nil || !found {
		return 0
	}
	days, err := strconv.Atoi(value)
	if err != nil || !slices.Contains(minimumAgeChoices, days) {
		return 0
	}
	return days
}

// SetMinimumReleaseAge sets the days a release must have been published
// before it is offered: 0, 1, 3 or 7.
func (service *Service) SetMinimumReleaseAge(days int) error {
	if !slices.Contains(minimumAgeChoices, days) {
		return fmt.Errorf("a release can wait 0, 1, 3 or 7 days, not %d", days)
	}
	service.mutex.RLock()
	settings := service.settings
	service.mutex.RUnlock()

	if settings == nil {
		return ErrNotConfigured
	}
	return settings.Set(minimumAgeSettingKey, strconv.Itoa(days))
}

// MinimumAgeOf is the time a release must have been published before it is
// offered. It is a package function so it does not cross the Wails bridge.
func MinimumAgeOf(service *Service) time.Duration {
	return time.Duration(service.MinimumReleaseAge()) * 24 * time.Hour
}
