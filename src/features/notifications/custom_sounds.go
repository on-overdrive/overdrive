package notifications

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// customSoundPrefix marks a sound the user imported, such as "custom:ding.mp3".
const customSoundPrefix = "custom:"

// maximumCustomSoundSize bounds an imported sound, which the interface loads
// whole to play it.
const maximumCustomSoundSize = 5 * 1024 * 1024

// customSoundTypes are the audio files the interface can play, by extension.
var customSoundTypes = map[string]string{
	".mp3":  "audio/mpeg",
	".wav":  "audio/wav",
	".ogg":  "audio/ogg",
	".m4a":  "audio/mp4",
	".aac":  "audio/aac",
	".flac": "audio/flac",
}

// unsafeFileNameCharacters are replaced in the name an imported sound is kept under.
var unsafeFileNameCharacters = regexp.MustCompile(`[^A-Za-z0-9._ -]+`)

// CustomSound is a sound file the user imported.
type CustomSound struct {
	// Value is what a moment stores to play it, such as "custom:ding.mp3".
	Value string `json:"value"`
	// Label is the file name without its extension.
	Label string `json:"label"`
}

// SetSoundsDirectory sets the folder imported sounds are kept in.
func (notifier *Notifier) SetSoundsDirectory(directory string) {
	notifier.mutex.Lock()
	defer notifier.mutex.Unlock()
	notifier.soundsDirectory = directory
}

func (notifier *Notifier) customSoundsDirectory() string {
	notifier.mutex.Lock()
	defer notifier.mutex.Unlock()
	return notifier.soundsDirectory
}

// CustomSounds lists the imported sounds, by name.
func (notifier *Notifier) CustomSounds() []CustomSound {
	sounds := []CustomSound{}
	directory := notifier.customSoundsDirectory()
	if directory == "" {
		return sounds
	}
	entries, _ := os.ReadDir(directory)
	for _, entry := range entries {
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if entry.IsDir() || customSoundTypes[extension] == "" {
			continue
		}
		sounds = append(sounds, CustomSound{
			Value: customSoundPrefix + entry.Name(),
			Label: strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
		})
	}
	sort.Slice(sounds, func(left, right int) bool {
		return strings.ToLower(sounds[left].Label) < strings.ToLower(sounds[right].Label)
	})
	return sounds
}

// ImportSound copies an audio file into the sounds folder and returns the
// sound to choose for a moment.
func (notifier *Notifier) ImportSound(path string) (CustomSound, error) {
	directory := notifier.customSoundsDirectory()
	if directory == "" {
		return CustomSound{}, failures.New(failures.KindInvalidInput, "sounds cannot be imported")
	}
	extension := strings.ToLower(filepath.Ext(path))
	if customSoundTypes[extension] == "" {
		return CustomSound{}, failures.New(failures.KindInvalidInput, "choose an MP3, WAV, OGG, M4A, AAC or FLAC file")
	}
	source, err := os.Open(path)
	if err != nil {
		return CustomSound{}, failures.Wrap(failures.KindNotFound, "could not open "+filepath.Base(path), err)
	}
	defer func() { _ = source.Close() }()
	information, err := source.Stat()
	if err != nil || information.IsDir() {
		return CustomSound{}, failures.New(failures.KindInvalidInput, filepath.Base(path)+" is not a file")
	}
	if information.Size() > maximumCustomSoundSize {
		return CustomSound{}, failures.New(failures.KindInvalidInput, fmt.Sprintf("a sound may weigh at most %d MiB", maximumCustomSoundSize/1024/1024))
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return CustomSound{}, fmt.Errorf("creating the sounds folder: %w", err)
	}

	label := strings.TrimSpace(unsafeFileNameCharacters.ReplaceAllString(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), "-"))
	label = strings.Trim(label, ".")
	if label == "" {
		label = "sound"
	}
	name := label + extension
	for counter := 2; ; counter++ {
		if _, err := os.Stat(filepath.Join(directory, name)); os.IsNotExist(err) {
			break
		}
		name = fmt.Sprintf("%s %d%s", label, counter, extension)
	}
	destination, err := os.Create(filepath.Join(directory, name))
	if err != nil {
		return CustomSound{}, fmt.Errorf("copying the sound: %w", err)
	}
	if _, err := io.Copy(destination, io.LimitReader(source, maximumCustomSoundSize)); err != nil {
		_ = destination.Close()
		_ = os.Remove(destination.Name())
		return CustomSound{}, fmt.Errorf("copying the sound: %w", err)
	}
	if err := destination.Close(); err != nil {
		return CustomSound{}, fmt.Errorf("copying the sound: %w", err)
	}
	return CustomSound{Value: customSoundPrefix + name, Label: strings.TrimSuffix(name, extension)}, nil
}

// RemoveCustomSound deletes an imported sound; the moments playing it go back
// to the system sound.
func (notifier *Notifier) RemoveCustomSound(sound string) error {
	path, err := notifier.customSoundPath(sound)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("deleting the sound: %w", err)
	}
	for _, moment := range soundMoments {
		if notifier.soundOf(moment) == sound {
			if err := notifier.settings.Set(soundSettingKeyPrefix+moment, systemSound); err != nil {
				return err
			}
		}
	}
	return nil
}

// CustomSoundData returns an imported sound as a data URL the interface plays.
func (notifier *Notifier) CustomSoundData(sound string) (string, error) {
	path, err := notifier.customSoundPath(sound)
	if err != nil {
		return "", err
	}
	information, err := os.Stat(path)
	if err != nil {
		return "", failures.Wrap(failures.KindNotFound, "the sound "+strings.TrimPrefix(sound, customSoundPrefix)+" is gone", err)
	}
	if information.Size() > maximumCustomSoundSize {
		return "", failures.New(failures.KindInvalidInput, "the sound is too large to play")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading the sound: %w", err)
	}
	mediaType := customSoundTypes[strings.ToLower(filepath.Ext(path))]
	return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(content), nil
}

// customSoundPath resolves an imported sound to its file, refusing any name
// that would leave the sounds folder.
func (notifier *Notifier) customSoundPath(sound string) (string, error) {
	name, isCustom := strings.CutPrefix(sound, customSoundPrefix)
	directory := notifier.customSoundsDirectory()
	if !isCustom || directory == "" || name == "" || name != filepath.Base(name) || strings.HasPrefix(name, ".") ||
		customSoundTypes[strings.ToLower(filepath.Ext(name))] == "" {
		return "", failures.New(failures.KindInvalidInput, "unknown sound")
	}
	return filepath.Join(directory, name), nil
}

// isCustomSound reports whether a sound names an imported file that exists.
func (notifier *Notifier) isCustomSound(sound string) bool {
	path, err := notifier.customSoundPath(sound)
	if err != nil {
		return false
	}
	information, err := os.Stat(path)
	return err == nil && !information.IsDir()
}
