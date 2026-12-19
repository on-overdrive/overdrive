package updates

import "testing"

func TestChannelIsStableUntilChosen(t *testing.T) {
	settings := memorySettings{}
	service := NewService(settings)
	if channel := service.Channel(); channel != ChannelStable {
		t.Fatalf("channel = %q; want stable until chosen", channel)
	}
	if err := service.SetChannel(ChannelDevelopment); err != nil {
		t.Fatal(err)
	}
	if channel := service.Channel(); channel != ChannelDevelopment {
		t.Fatalf("channel = %q; want dev", channel)
	}
	if err := service.SetChannel("nightly"); err == nil {
		t.Fatal("an unknown channel should be refused")
	}
	settings[channelSettingKey] = "nightly"
	if channel := service.Channel(); channel != ChannelStable {
		t.Fatalf("channel = %q; want stable for an unknown stored value", channel)
	}
}

func TestChangesBetweenShowsTheUnreleasedChangesOfADevelopmentVersion(t *testing.T) {
	versions := parseChangelog(sampleChangelog)

	changes := changesBetween(versions, "0.9.0", "0.10.0-dev")
	if len(changes) != 1 || changes[0].Version != "0.10.0-dev" {
		t.Fatalf("got %+v", changes)
	}
	if got := changes[0].Sections[0].Items[0]; got != "Something not shipped yet." {
		t.Errorf("got %q, want the unreleased change", got)
	}
}
