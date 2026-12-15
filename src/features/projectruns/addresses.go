package projectruns

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

const (
	// maximumAddresses bounds the addresses kept for a run: the first ones
	// are the servers it starts, the later ones mostly come from its logs.
	maximumAddresses = 3
	// maximumPendingLength bounds the unfinished line kept between two chunks.
	maximumPendingLength = 4 * 1024
)

var (
	// localURL is an address of this computer, as development servers print it.
	localURL = regexp.MustCompile(`(?i)\b(https?)://((?:[\w-]+\.)*localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\])(?::(\d{1,5}))?(/[^\s"'<>()\[\]]*)?`)
	// announcedPort is a server that tells its port only, such as "Tomcat
	// started on port 8080 (http) with context path '/api'".
	announcedPort = regexp.MustCompile(`(?i)\b(?:started|listening|running|serving|ready)\s+(?:on|at)\s+(?:port(?:\(s\))?:?\s*|(?:0\.0\.0\.0|\[::\])?:)(\d{2,5})\b(?:\s*\((https?)\))?(?:\s+with context path '(/[^']*)')?`)
	// liveReload is the server telling the browser to reload, not a page.
	liveReload = regexp.MustCompile(`(?i)live\s?reload`)
	// cursorMove places the cursor elsewhere: the Windows console prints it
	// in place of a new line.
	cursorMove = regexp.MustCompile(`\x1b\[[0-9;]*[Hf]`)
	// cursorForward is printed by the Windows console in place of spaces.
	cursorForward = regexp.MustCompile(`\x1b\[\d*C`)
)

// addressScanner finds where the application of a run answers, from what it
// prints.
type addressScanner struct {
	pending string
	found   []string
}

// scan reads the next output and reports whether it told a new address.
func (scanner *addressScanner) scan(chunk []byte) bool {
	if len(scanner.found) >= maximumAddresses {
		return false
	}
	text := cursorMove.ReplaceAllString(scanner.pending+string(chunk), "\n")
	end := strings.LastIndexByte(text, '\n') + 1
	scanner.pending = text[max(end, len(text)-maximumPendingLength):]
	before := len(scanner.found)
	for line := range strings.Lines(text[:end]) {
		scanner.scanLine(terminaltext.Plain([]byte(cursorForward.ReplaceAllString(line, " "))))
	}
	return len(scanner.found) > before
}

func (scanner *addressScanner) scanLine(line string) {
	if liveReload.MatchString(line) {
		return
	}
	for _, match := range localURL.FindAllStringSubmatch(line, -1) {
		scanner.add(strings.ToLower(match[1]), match[2], match[3], strings.TrimRight(match[4], ".,;:"))
	}
	if match := announcedPort.FindStringSubmatch(line); match != nil {
		scanner.add(cmp.Or(strings.ToLower(match[2]), "http"), "localhost", match[1], match[3])
	}
}

// knows reports whether an address of the port was found already.
func (scanner *addressScanner) knows(port string) bool {
	return slices.ContainsFunc(scanner.found, func(address string) bool {
		return localURL.FindStringSubmatch(address)[3] == port
	})
}

// add keeps the first address of each port.
func (scanner *addressScanner) add(scheme string, host string, port string, path string) {
	if len(scanner.found) >= maximumAddresses || scanner.knows(port) {
		return
	}
	// A server listening on every address of the computer answers on this one.
	if host == "0.0.0.0" || host == "[::]" {
		host = "localhost"
	}
	address := scheme + "://" + host
	if port != "" {
		address += ":" + port
	}
	scanner.found = append(scanner.found, address+path)
}
