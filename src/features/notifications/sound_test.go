package notifications

import "testing"

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

func TestSoundsAreChosenPerMoment(t *testing.T) {
	notifier := NewNotifier(memorySettings{}, nil, nil)

	if err := notifier.SetSound(momentQuestion, "beep"); err != nil {
		t.Fatal(err)
	}

	expected := Sounds{Question: "beep", Finished: systemSound, Failure: systemSound}
	if sounds := notifier.Sounds(); sounds != expected {
		t.Fatalf("Sounds() = %+v", sounds)
	}
	if notifier.SetSound(momentQuestion, "../secret") == nil || notifier.SetSound("other", noSound) == nil {
		t.Fatal("SetSound() accepted an unknown sound or moment")
	}
}
