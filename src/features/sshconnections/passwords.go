package sshconnections

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// secretNamePrefix comes before the identifier of a connection in the name of
// its saved password.
const secretNamePrefix = "ssh-password-"

// maximumPasswordSize is what the secret stores take in one value.
const maximumPasswordSize = 1024

// resolveTimeout bounds reading the ssh configuration of a host.
const resolveTimeout = 10 * time.Second

// sessionPasswordLifetime is how long a password waits for the ssh of a
// terminal to ask for it: the user may first have a host key to accept.
const sessionPasswordLifetime = 2 * time.Minute

// privateDirectoryMode keeps other users out.
const privateDirectoryMode = 0o700

// privateFileMode keeps other users out of a file.
const privateFileMode = 0o600

// Passwords keeps the passwords the user saved, and hands a password to one
// run of ssh. ssh asks the Overdrive executable for it, which reads it from a
// private file, once: it never shows in arguments or variables, which other
// programs can list.
type Passwords struct {
	secrets    Secrets
	executable string
	directory  string
}

// NewPasswords returns the passwords handed over through files of the
// directory. Those an interrupted run left there are removed.
func NewPasswords(secrets Secrets, executable string, directory string) *Passwords {
	_ = os.RemoveAll(directory)
	return &Passwords{secrets: secrets, executable: executable, directory: directory}
}

// save keeps the password of a connection. It is encoded, since the Keychain
// tool prints only plain text back as it was.
func (passwords *Passwords) save(connectionID string, password string) error {
	return passwords.secrets.Set(secretNamePrefix+connectionID, base64.StdEncoding.EncodeToString([]byte(password)))
}

func (passwords *Passwords) forget(connectionID string) error {
	return passwords.secrets.Delete(secretNamePrefix + connectionID)
}

// saved returns the password saved for a connection, and fails without one.
func (passwords *Passwords) saved(connection Connection) (string, error) {
	encoded, found, err := passwords.secrets.Get(secretNamePrefix + connection.ID)
	if err != nil {
		return "", err
	}
	if !found {
		return "", failures.New(failures.KindInvalidInput, "no "+connection.secretName()+" is saved for "+connection.Name+": type it in the settings of the connection")
	}
	password, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("reading the %s of %s: %w", connection.secretName(), connection.Name, err)
	}
	return string(password), nil
}

// handedPassword is what the executable reads when ssh asks for a password.
type handedPassword struct {
	// Host is the only host the password is for, as ssh names it when it asks.
	Host     string `json:"host"`
	Password string `json:"password"`
	// Passphrase opens the keys of a connection that signs in with one; empty
	// until the user typed it.
	Passphrase string `json:"passphrase"`
}

// handOver prepares the environment of one run of ssh or scp, and what
// removes the secret once it ended. The secret is the password or, for a
// connection with a key, the passphrase: without one, ssh only notes the key
// that needs it, which lockedKeyOf reads.
func (passwords *Passwords) handOver(ctx context.Context, connection Connection, secret string) (map[string]string, func(), error) {
	if passwords.executable == "" {
		return nil, nil, failures.New(failures.KindExecutableMissing, "the Overdrive executable was not found, which hands the password to ssh")
	}
	handed := handedPassword{Passphrase: secret}
	if connection.usesPassword() {
		host, err := promptHost(ctx, connection)
		if err != nil {
			return nil, nil, err
		}
		handed = handedPassword{Host: host, Password: secret}
	}
	path, err := passwords.write(handed)
	if err != nil {
		return nil, nil, fmt.Errorf("handing the password to ssh: %w", err)
	}
	environment := map[string]string{
		"SSH_ASKPASS":         passwords.executable,
		"SSH_ASKPASS_REQUIRE": "force",
		passwordFileVariable:  path,
	}
	return environment, func() {
		_ = os.Remove(path)
		_ = os.Remove(path + askedKeysSuffix)
	}, nil
}

func (passwords *Passwords) write(handed handedPassword) (string, error) {
	content, err := json.Marshal(handed)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(passwords.directory, privateDirectoryMode); err != nil {
		return "", err
	}
	// CreateTemp gives the file to the user alone.
	file, err := os.CreateTemp(passwords.directory, "password-*")
	if err != nil {
		return "", err
	}
	_, err = file.Write(content)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	return filepath.Abs(file.Name())
}

// promptHost returns the host as ssh names it when it asks for a password,
// once the configuration of the user is applied.
func promptHost(ctx context.Context, connection Connection) (string, error) {
	result, err := execute(ctx, configurationArguments(connection), nil, resolveTimeout)
	if err != nil {
		return "", err
	}
	if host := hostOfConfiguration(result.Output); result.ExitCode == 0 && host != "" {
		return host, nil
	}
	return "", failures.New(failures.KindInvalidInput, "could not read the ssh configuration of "+connection.Host+": "+strings.TrimSpace(result.Errors))
}

// hostOfConfiguration reads what `ssh -G` prints.
func hostOfConfiguration(configuration string) string {
	host := ""
	for _, line := range strings.Split(configuration, "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		switch key {
		case "hostkeyalias":
			return value
		case "hostname":
			host = value
		}
	}
	return host
}

// validatePassword refuses what cannot be typed at a prompt.
func validatePassword(password string) error {
	if len(password) > maximumPasswordSize {
		return failures.New(failures.KindInvalidInput, "the password or the passphrase is too long")
	}
	if strings.ContainsFunc(password, unicode.IsControl) {
		return failures.New(failures.KindInvalidInput, "the password or the passphrase holds a line break or another control character")
	}
	return nil
}
