package sshconnections

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
)

// passwordFileVariable names the file holding the password, for the Overdrive
// executable ssh runs to ask for it.
const passwordFileVariable = "OVERDRIVE_SSH_PASSWORD_FILE"

// terminalVariable tells that ssh runs in a terminal, where the user can
// accept the key of a new host.
const terminalVariable = "OVERDRIVE_SSH_TERMINAL"

// IsPasswordPrompt reports whether ssh runs this process to ask for a password.
func IsPasswordPrompt() bool {
	return os.Getenv(passwordFileVariable) != ""
}

// AnswerPasswordPrompt prints the password or the passphrase ssh asks for, and
// returns the exit code. It answers no other question, nor the prompt of another host, such
// as the one ssh jumps through.
func AnswerPasswordPrompt(arguments []string, output io.Writer) int {
	prompt := strings.Join(arguments, " ")
	if strings.Contains(prompt, "(yes/no") {
		return answerOnTerminal(prompt, output)
	}
	path := os.Getenv(passwordFileVariable)
	var password string
	var err error
	if key, asked := keyOfPrompt(prompt); asked {
		password, err = passphraseFor(path, key)
	} else {
		password, err = takePassword(path, prompt)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "overdrive: "+err.Error())
		return 1
	}
	if _, err := fmt.Fprintln(output, password); err != nil {
		return 1
	}
	return 0
}

// takePassword reads the password for the host that asks, and removes it: ssh
// asking again means it was refused.
func takePassword(path string, prompt string) (string, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("the password was already used or refused")
	}
	if err != nil {
		return "", err
	}
	var handed handedPassword
	if err := json.Unmarshal(content, &handed); err != nil {
		return "", err
	}
	if !asksPasswordOf(prompt, handed.Host) {
		return "", errors.New("the password is not for this prompt: " + prompt)
	}
	if err := os.Remove(path); err != nil {
		return "", err
	}
	return handed.Password, nil
}

// asksPasswordOf reports whether ssh asks for the password of the host:
// "user@host's password:", or "(user@host) " before a text the server chose.
func asksPasswordOf(prompt string, host string) bool {
	prompt, host = strings.ToLower(strings.TrimSpace(prompt)), strings.ToLower(host)
	if host == "" {
		return false
	}
	if rest, found := strings.CutPrefix(prompt, "("); found {
		destination, text, _ := strings.Cut(rest, ")")
		return strings.HasSuffix(destination, "@"+host) && strings.Contains(text, "password")
	}
	return strings.HasSuffix(prompt, "@"+host+"'s password:")
}

// answerOnTerminal lets the user of a terminal answer whether to trust the
// key of a new host. Elsewhere there is nobody to ask.
func answerOnTerminal(prompt string, output io.Writer) int {
	if os.Getenv(terminalVariable) == "" {
		return 1
	}
	inputPath, outputPath := "/dev/tty", "/dev/tty"
	if runtime.GOOS == "windows" {
		inputPath, outputPath = "CONIN$", "CONOUT$"
	}
	input, err := os.OpenFile(inputPath, os.O_RDWR, 0)
	if err != nil {
		return 1
	}
	defer func() { _ = input.Close() }()
	screen, err := os.OpenFile(outputPath, os.O_RDWR, 0)
	if err != nil {
		return 1
	}
	defer func() { _ = screen.Close() }()
	fmt.Fprint(screen, prompt)
	answer, err := bufio.NewReader(input).ReadString('\n')
	if err != nil {
		return 1
	}
	fmt.Fprintln(output, strings.TrimSpace(answer))
	return 0
}
