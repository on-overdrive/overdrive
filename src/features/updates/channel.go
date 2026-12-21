package updates

import (
	"fmt"
	"slices"
)

// Channel is the kind of releases the application updates to.
type Channel string

const (
	// ChannelStable offers the releases published from the main branch.
	ChannelStable Channel = "stable"
	// ChannelDevelopment also offers the prereleases published from the
	// develop branch, tagged such as v1.2.3-dev or v1.2.3-dev2.
	ChannelDevelopment Channel = "dev"
)

// channelSettingKey stores the channel the user chose.
const channelSettingKey = "updates.channel"

var channelChoices = []Channel{ChannelStable, ChannelDevelopment}

// Channel returns the channel updates come from, stable until the user
// chooses otherwise.
func (service *Service) Channel() Channel {
	service.mutex.RLock()
	settings := service.settings
	service.mutex.RUnlock()

	if settings == nil {
		return ChannelStable
	}
	value, found, err := settings.Get(channelSettingKey)
	if err != nil || !found || !slices.Contains(channelChoices, Channel(value)) {
		return ChannelStable
	}
	return Channel(value)
}

// SetChannel sets the channel updates come from. The next check reads it; a
// newer version already running stays until the channel catches up with it.
func (service *Service) SetChannel(channel Channel) error {
	if !slices.Contains(channelChoices, channel) {
		return fmt.Errorf("the update channel is stable or dev, not %q", channel)
	}
	service.mutex.RLock()
	settings := service.settings
	service.mutex.RUnlock()

	if settings == nil {
		return ErrNotConfigured
	}
	return settings.Set(channelSettingKey, string(channel))
}
