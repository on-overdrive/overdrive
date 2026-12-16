package notifications

import (
	"os"
	"path/filepath"
	"testing"
)

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

func TestMomentsFollowTheSoundTheySharedUntilOneIsChosen(t *testing.T) {
	notifier := NewNotifier(memorySettings{}, nil, nil)
	for _, choice := range [][2]string{{momentFailure, "beep"}, {momentFinished, "chime"}, {momentBuildFailed, noSound}} {
		if err := notifier.SetSound(choice[0], choice[1]); err != nil {
			t.Fatal(err)
		}
	}

	sounds := notifier.Sounds()
	if sounds.Script != "beep" || sounds.BuildPassed != "chime" || sounds.Merged != "chime" ||
		sounds.BuildFailed != noSound || sounds.PullRequest != systemSound {
		t.Fatalf("Sounds() = %+v", sounds)
	}
}

func TestSoundsAreChosenPerMoment(t *testing.T) {
	notifier := NewNotifier(memorySettings{}, nil, nil)

	if err := notifier.SetSound(momentQuestion, "beep"); err != nil {
		t.Fatal(err)
	}

	expected := Sounds{
		Question: "beep", Finished: systemSound, Failure: systemSound,
		Script: systemSound, SSH: "beep", BuildPassed: systemSound, BuildFailed: systemSound,
		PullRequest: systemSound, Merged: systemSound, Usage: systemSound,
	}
	if sounds := notifier.Sounds(); sounds != expected {
		t.Fatalf("Sounds() = %+v", sounds)
	}
	if notifier.SetSound(momentQuestion, "../secret") == nil || notifier.SetSound("other", noSound) == nil {
		t.Fatal("SetSound() accepted an unknown sound or moment")
	}
}

func TestBundledSoundsCanBeChosenAndShipWithTheInterface(t *testing.T) {
	notifier := NewNotifier(memorySettings{}, nil, nil)
	for _, sound := range bundledSounds {
		if err := notifier.SetSound(momentFinished, sound); err != nil {
			t.Errorf("SetSound(%q) = %v", sound, err)
		}
		if _, err := os.Stat(filepath.Join("..", "..", "..", "frontend", "public", "sounds", sound+".mp3")); err != nil {
			t.Errorf("the sound %q has no file: %v", sound, err)
		}
	}
}

func TestImportedSoundsArePlayableChosenAndRemoved(t *testing.T) {
	notifier := NewNotifier(memorySettings{}, nil, nil)
	notifier.SetSoundsDirectory(filepath.Join(t.TempDir(), "sounds"))
	source := filepath.Join(t.TempDir(), "My ding!.mp3")
	if err := os.WriteFile(source, []byte("ID3"), 0o644); err != nil {
		t.Fatal(err)
	}

	sound, err := notifier.ImportSound(source)
	if err != nil {
		t.Fatal(err)
	}
	if sound.Value != "custom:My ding-.mp3" || sound.Label != "My ding-" {
		t.Fatalf("imported = %+v", sound)
	}
	again, err := notifier.ImportSound(source)
	if err != nil || again.Value != "custom:My ding- 2.mp3" {
		t.Fatalf("second import = %+v, %v", again, err)
	}
	if sounds := notifier.CustomSounds(); len(sounds) != 2 {
		t.Fatalf("CustomSounds() = %+v", sounds)
	}
	data, err := notifier.CustomSoundData(sound.Value)
	if err != nil || data != "data:audio/mpeg;base64,SUQz" {
		t.Fatalf("CustomSoundData() = %q, %v", data, err)
	}

	if err := notifier.SetSound(momentFinished, sound.Value); err != nil {
		t.Fatal(err)
	}
	if err := notifier.RemoveCustomSound(sound.Value); err != nil {
		t.Fatal(err)
	}
	if notifier.Sounds().Finished != systemSound {
		t.Fatalf("the moment kept a removed sound: %+v", notifier.Sounds())
	}
	if notifier.SetSound(momentFinished, sound.Value) == nil {
		t.Fatal("SetSound() accepted a removed sound")
	}
}

func TestImportSoundRefusesOtherFiles(t *testing.T) {
	notifier := NewNotifier(memorySettings{}, nil, nil)
	notifier.SetSoundsDirectory(t.TempDir())
	text := filepath.Join(t.TempDir(), "notes.txt")
	large := filepath.Join(t.TempDir(), "large.wav")
	_ = os.WriteFile(text, []byte("hello"), 0o644)
	_ = os.WriteFile(large, make([]byte, maximumCustomSoundSize+1), 0o644)
	for _, path := range []string{text, large, filepath.Join(t.TempDir(), "missing.mp3")} {
		if _, err := notifier.ImportSound(path); err == nil {
			t.Errorf("ImportSound(%s) succeeded", filepath.Base(path))
		}
	}
	for _, sound := range []string{"custom:../secret.mp3", "custom:.hidden.mp3", "custom:notes.txt", "beep"} {
		if _, err := notifier.CustomSoundData(sound); err == nil {
			t.Errorf("CustomSoundData(%q) succeeded", sound)
		}
	}
}

func TestKindsAreTurnedOffOneByOne(t *testing.T) {
	notifier := NewNotifier(memorySettings{}, nil, nil)
	for kind, enabled := range notifier.Kinds() {
		if !enabled {
			t.Fatalf("%s is off by default", kind)
		}
	}
	if err := notifier.SetKindEnabled(EntryKindBuild, false); err != nil {
		t.Fatal(err)
	}
	kinds := notifier.Kinds()
	if kinds[EntryKindBuild] || !kinds[EntryKindQuestion] || len(kinds) != len(notificationKinds) {
		t.Fatalf("Kinds() = %+v", kinds)
	}
	if notifier.SetKindEnabled("other", false) == nil {
		t.Fatal("SetKindEnabled() accepted an unknown kind")
	}
}
