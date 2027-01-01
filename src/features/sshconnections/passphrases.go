package sshconnections

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// sshFailedExitCode is the exit code of ssh when it fails itself, rather than
// the command it runs.
const sshFailedExitCode = 255

// passphrasePrompt starts the prompt for the passphrase of a key, followed by
// its path in quotes.
const passphrasePrompt = "enter passphrase for key "

// passphrasePrompts is how many times ssh asks for the passphrase of a key
// before it gives up on it.
const passphrasePrompts = 3

// askedKeysSuffix names, after the file handed to ssh, the one that notes the
// keys it asked the passphrase of.
const askedKeysSuffix = ".keys"

// askedKey is a key ssh asked the passphrase of, one JSON object a line.
type askedKey struct {
	Path string `json:"path"`
	// Answered tells that the passphrase was given.
	Answered bool `json:"answered"`
}

// lockedKey is a key ssh could not use without its passphrase.
type lockedKey struct {
	path    string
	refused bool
}

// explanation tells the user what to do.
func (locked lockedKey) explanation() string {
	if locked.refused {
		return "this passphrase does not open the key " + locked.path
	}
	return "type the passphrase of the key " + locked.path
}

// keyOfPrompt returns the path of the key whose passphrase ssh asks for.
func keyOfPrompt(prompt string) (string, bool) {
	prompt = strings.TrimSpace(prompt)
	if len(prompt) < len(passphrasePrompt) || !strings.EqualFold(prompt[:len(passphrasePrompt)], passphrasePrompt) {
		return "", false
	}
	path := strings.Trim(strings.TrimSuffix(prompt[len(passphrasePrompt):], ":"), "'\"")
	return path, path != ""
}

// passphraseFor reads the passphrase for a key ssh asks for, and notes the key.
func passphraseFor(path string, key string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var handed handedPassword
	if err := json.Unmarshal(content, &handed); err != nil {
		return "", err
	}
	if err := noteAskedKey(path, askedKey{Path: key, Answered: handed.Passphrase != ""}); err != nil {
		return "", err
	}
	if handed.Passphrase == "" {
		return "", errors.New("the key " + key + " needs its passphrase")
	}
	return handed.Passphrase, nil
}

// lockedKeyOf returns a key that stayed locked in a run of ssh given the
// environment. ssh asks again for a passphrase that was wrong, until
// passphrasePrompts; fewer may come from the hosts it jumps through, which
// use the same key.
func lockedKeyOf(environment map[string]string) (lockedKey, bool) {
	asked, err := readAskedKeys(environment[passwordFileVariable])
	if err != nil {
		return lockedKey{}, false
	}
	answers := map[string]int{}
	for _, key := range asked {
		if !key.Answered {
			return lockedKey{path: key.Path}, true
		}
		if answers[key.Path]++; answers[key.Path] >= passphrasePrompts {
			return lockedKey{path: key.Path, refused: true}, true
		}
	}
	return lockedKey{}, false
}

func readAskedKeys(path string) ([]askedKey, error) {
	content, err := os.ReadFile(path + askedKeysSuffix)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	asked := []askedKey{}
	for line := range strings.Lines(string(content)) {
		var key askedKey
		if err := json.Unmarshal([]byte(line), &key); err != nil {
			return nil, err
		}
		asked = append(asked, key)
	}
	return asked, nil
}

func noteAskedKey(path string, key askedKey) error {
	line, err := json.Marshal(key)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path+askedKeysSuffix, os.O_APPEND|os.O_CREATE|os.O_WRONLY, privateFileMode)
	if err != nil {
		return err
	}
	_, err = file.Write(append(line, '\n'))
	return errors.Join(err, file.Close())
}
