package claudeaccounts

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

// knownMacBrowsers are the browsers looked for in the applications folders
// of macOS, by the name of their application.
var knownMacBrowsers = []string{
	"Safari", "Google Chrome", "Firefox", "Arc", "Brave Browser", "Microsoft Edge",
	"Chromium", "Vivaldi", "Opera", "Orion", "Zen", "Dia", "Comet",
}

// knownLinuxBrowsers are the browsers looked for on the PATH of Linux, by
// their command.
var knownLinuxBrowsers = []string{
	"firefox", "google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
	"brave-browser", "microsoft-edge", "vivaldi", "opera", "zen-browser",
}

// Browsers lists the browsers installed on this computer that a sign-in can
// open in. Empty where Overdrive cannot choose the browser of Claude Code,
// as on Windows: the default one opens.
func (service *Service) Browsers() []string {
	browsers := []string{}
	switch runtime.GOOS {
	case "darwin":
		for _, name := range knownMacBrowsers {
			for _, folder := range []string{"/Applications", filepath.Join(service.home, "Applications")} {
				if _, err := os.Stat(filepath.Join(folder, name+".app")); err == nil {
					browsers = append(browsers, name)
					break
				}
			}
		}
	case "linux":
		for _, command := range knownLinuxBrowsers {
			if _, err := exec.LookPath(command); err == nil {
				browsers = append(browsers, command)
			}
		}
	}
	return browsers
}

// browserEnvironment makes Claude Code open its links in the browser given:
// it opens them with the "open" command of macOS, or "xdg-open" on Linux,
// found on the PATH, so a script of that name placed first sends them to the
// browser. Nothing for the default browser, or where it cannot be chosen.
func browserEnvironment(browser string) (map[string]string, error) {
	if browser == "" {
		return nil, nil
	}
	var name, script string
	switch runtime.GOOS {
	case "darwin":
		name = "open"
		script = "#!/bin/sh\nexec /usr/bin/open -a " + shellQuote(browser) + " \"$@\"\n"
	case "linux":
		name = "xdg-open"
		script = "#!/bin/sh\nexec " + shellQuote(browser) + " \"$@\" >/dev/null 2>&1 &\n"
	default:
		return nil, nil
	}
	folder, err := os.MkdirTemp("", "overdrive-sign-in-")
	if err != nil {
		return nil, fmt.Errorf("preparing the browser of the sign-in: %w", err)
	}
	if err := os.WriteFile(filepath.Join(folder, name), []byte(script), 0o700); err != nil {
		return nil, fmt.Errorf("preparing the browser of the sign-in: %w", err)
	}
	// The terminal replaces the PATH with this one, so it starts from the PATH
	// terminals get.
	return map[string]string{"PATH": folder + string(os.PathListSeparator) + executablelookup.SearchPath()}, nil
}

// shellQuote quotes a word for a POSIX shell.
func shellQuote(word string) string {
	return "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
}
