package confinement

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// sandboxProgram comes with macOS, which runs the sandbox of Claude Code too.
const sandboxProgram = "/usr/bin/sandbox-exec"

// profileStart closes the ways out of the sandbox other than the files. The
// system services left are those the sandbox of Claude Code leaves its
// commands, but the ones that give the keychain or open applications.
const profileStart = `(version 1)
(allow default)
(deny appleevent-send file-mount job-creation lsopen mach-lookup mach-priv-task-port mach-task-name network* process-info* signal system-socket)
(deny sysctl-read (sysctl-name-prefix "kern.procargs"))
(allow process-info* (target same-sandbox))
(allow signal (target same-sandbox))
(allow system-socket (socket-domain AF_UNIX))
(allow mach-lookup
  (global-name "com.apple.FontObjectsServer")
  (global-name "com.apple.PowerManagement.control")
  (global-name "com.apple.audio.systemsoundserver")
  (global-name "com.apple.bsd.dirhelper")
  (global-name "com.apple.distributed_notifications@Uv3")
  (global-name "com.apple.fonts")
  (global-name "com.apple.logd")
  (global-name "com.apple.lsd.mapdb")
  (global-name "com.apple.system.logger")
  (global-name "com.apple.system.notification_center")
  (global-name "com.apple.system.opendirectoryd.libinfo")
  (global-name "com.apple.system.opendirectoryd.membership"))
(allow network-bind (local ip "*:*"))
(allow network-inbound (local ip "*:*"))
(allow network-outbound (remote ip "localhost:*"))
(deny network-outbound (remote ip "localhost:53"))
(deny file-write*)
(allow file-write* (literal "/dev/null") (literal "/dev/zero") (literal "/dev/dtracehelper") (regex #"^/dev/fd/"))
`

// terminalAccess lets a program open its own terminal, and no other one.
const terminalAccess = `(allow file-write* (literal "/dev/tty"))
`

// Apply has a command that did not start yet run confined. The function it
// returns has to be called once the command ended.
func (confined Command) Apply(command *exec.Cmd) (func() error, error) {
	profile, err := confined.profile()
	if err != nil {
		return nil, err
	}
	command.Args = append([]string{sandboxProgram, "-p", profile, command.Path}, command.Args[1:]...)
	command.Path = sandboxProgram
	if command.Env == nil {
		command.Env = os.Environ()
	}
	command.Env = confined.Environment(command.Env)
	return func() error { return nil }, nil
}

// profile is the sandbox in the language of macOS, where the last rule that
// matches decides.
func (confined Command) profile() (string, error) {
	rules, err := confined.rules()
	if err != nil {
		return "", err
	}
	profile, pins := strings.Builder{}, strings.Builder{}
	profile.WriteString(profileStart)
	if confined.serving {
		profile.WriteString(terminalAccess)
	}
	for _, each := range rules {
		path := quoted(each.path)
		switch each.access {
		case writable:
			// Programs that look for the real path of a folder ask for that of
			// each one that holds it.
			for folder := filepath.Dir(each.path); holds(rules, hidden, folder); folder = filepath.Dir(folder) {
				profile.WriteString("(allow file-read-metadata (literal " + quoted(folder) + "))\n")
			}
			profile.WriteString("(allow file-read* file-write* (subpath " + path + "))\n")
			profile.WriteString("(allow network-bind (local unix-socket (subpath " + path + ")))\n")
			profile.WriteString("(allow network-outbound (remote unix-socket (subpath " + path + ")))\n")
			pins.WriteString("(deny file-write-unlink (literal " + path + "))\n")
		case pinned:
			pins.WriteString("(deny file-write-unlink (literal " + path + "))\n")
		case readOnly:
			profile.WriteString("(deny file-write* file-link (subpath " + path + ")" + inAnyCase(each.path) + ")\n")
		case hidden:
			profile.WriteString("(deny file-read* file-write* file-link (subpath " + path + "))\n")
		}
	}
	return profile.String() + pins.String(), nil
}

func quoted(path string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(path) + `"`
}

// inAnyCase matches a path however it is written: the disks of macOS take
// “Config” for “config”, and its sandbox does not. Left out for the rare path
// its patterns cannot hold.
func inAnyCase(path string) string {
	if strings.ContainsFunc(path, func(character rune) bool {
		return character == '"' || character > unicode.MaxASCII || unicode.IsControl(character)
	}) {
		return ""
	}
	pattern := strings.Builder{}
	for _, character := range path {
		if lower, upper := unicode.ToLower(character), unicode.ToUpper(character); lower != upper {
			pattern.WriteString("[" + string(lower) + string(upper) + "]")
		} else {
			pattern.WriteString(regexp.QuoteMeta(string(character)))
		}
	}
	return ` (regex #"^` + pattern.String() + `(/|$)")`
}
