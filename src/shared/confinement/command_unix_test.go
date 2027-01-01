//go:build darwin || linux

package confinement

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/process"
)

// sandboxed is a worktree, what is around it and the sandbox of its commands.
type sandboxed struct {
	root    string
	work    string
	secrets string
	command Command
}

func newSandboxed(t *testing.T) sandboxed {
	t.Helper()
	root := resolvedFolder(t)
	place := sandboxed{root: root, work: filepath.Join(root, "work"), secrets: filepath.Join(root, "secrets")}
	temporary := filepath.Join(root, "temporary")
	makeFolders(t, filepath.Join(place.work, "settings"), place.secrets, temporary)
	for path, content := range map[string]string{
		filepath.Join(place.work, "settings", "protected"): "before",
		filepath.Join(place.secrets, "key"):                "secret",
		filepath.Join(root, "outside"):                     "outside",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	place.command = Command{
		Confinement: Confinement{
			WritableFolders: []string{place.work}, TemporaryFolder: temporary,
			ProtectedPaths: []string{filepath.Join(place.work, "settings", "protected")},
		},
		HiddenPaths: []string{place.secrets},
	}
	if err := place.command.Try(context.Background()); err != nil {
		if os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") != "" {
			t.Fatal(err)
		}
		t.Skip("no sandbox can start here, as in another one:", err)
	}
	return place
}

func (place sandboxed) run(t *testing.T, script string) (string, error) {
	t.Helper()
	command := exec.Command("/bin/sh", "-c", script)
	command.Dir = place.work
	process.HideConsoleWindow(command)
	release, err := place.command.Apply(command)
	if err != nil {
		t.Fatal(err)
	}
	output, err := command.CombinedOutput()
	if releaseError := release(); err == nil {
		err = releaseError
	}
	return string(output), err
}

func TestAConfinedCommandWorksInItsFolders(t *testing.T) {
	place := newSandboxed(t)
	output, err := place.run(t, `echo made > made && echo more > "$TMPDIR/more" && mkdir settings/new && cat ../outside made "$TMPDIR/more"`)
	if err != nil || output != "outsidemade\nmore\n" {
		t.Fatalf("%q, %v", output, err)
	}
}

// The data of Overdrive is hidden, and may hold the temporary folders.
func TestATemporaryFolderWorksInAHiddenOne(t *testing.T) {
	place := newSandboxed(t)
	temporary, remove, err := MakeTemporaryFolder(filepath.Join(place.secrets, "temporary"))
	if err != nil {
		t.Fatal(err)
	}
	defer remove()
	place.command.TemporaryFolder = temporary
	script := `echo made > "$TMPDIR/made" && cat "$TMPDIR/made" && test -d "$TMPDIR/.." && test -d "$TMPDIR/../.." && cd "$TMPDIR" && pwd -P`
	if output, err := place.run(t, script); err != nil || output != "made\n"+temporary+"\n" {
		t.Errorf("%q, %v", output, err)
	}
	if output, err := place.run(t, `cat ../secrets/key`); err == nil || strings.Contains(output, "secret\n") || output == "secret" {
		t.Errorf("it read what is beside: %q, %v", output, err)
	}
}

// As TestACacheReplacedByALinkDoesNotOpenWhatItLeadsTo, where the system
// decides.
func TestAConfinedCommandDoesNotWriteThroughALinkedCache(t *testing.T) {
	place := newSandboxed(t)
	outside, cache := filepath.Join(place.root, "elsewhere"), filepath.Join(place.root, "cache")
	makeFolders(t, outside)
	replaceByLink(t, cache, outside)
	place.command.CacheFolders = []string{cache}
	if output, err := place.run(t, `echo made > ../cache/made`); err == nil {
		t.Errorf("it wrote through the link: %s", output)
	}
	if _, err := os.Stat(filepath.Join(outside, "made")); err == nil {
		t.Error("it made a file where the link leads")
	}
}

func TestAConfinedCommandCannot(t *testing.T) {
	place := newSandboxed(t)
	for name, script := range map[string]string{
		"write outside":              `echo changed > ../outside`,
		"create outside":             `echo made > ../made`,
		"write a protected file":     `echo changed > settings/protected`,
		"remove a protected file":    `rm -f settings/protected`,
		"replace a protected file":   `echo changed > new && mv -f new settings/protected`,
		"move its folder away":       `mv settings moved && echo changed > moved/protected`,
		"read a hidden file":         `cat ../secrets/key`,
		"link to a hidden file":      `ln ../secrets/key copy && cat copy`,
		"write with a child process": `sh -c 'sh -c "echo changed > ../outside"'`,
	} {
		t.Run(name, func(t *testing.T) {
			output, err := place.run(t, script)
			if err == nil {
				t.Errorf("it did: %s", output)
			}
			if strings.Contains(output, "secret\n") || output == "secret" {
				t.Errorf("it read the secret: %q", output)
			}
			for path, want := range map[string]string{
				filepath.Join(place.root, "outside"):               "outside",
				filepath.Join(place.work, "settings", "protected"): "before",
			} {
				if got, err := os.ReadFile(path); err != nil || string(got) != want {
					t.Errorf("%s holds %q, %v", path, got, err)
				}
			}
			if _, err := os.Stat(filepath.Join(place.root, "made")); err == nil {
				t.Error("it made a file outside")
			}
		})
	}
}

func TestAConfinedCommandReachesNoProgramOutside(t *testing.T) {
	place := newSandboxed(t)
	folder, err := os.MkdirTemp("/tmp", "outside")
	if err != nil {
		t.Skip("a socket needs a short path:", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	listener, err := net.Listen("unix", filepath.Join(folder, "socket"))
	if err != nil {
		t.Skip("no socket here:", err)
	}
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("answered"))
	})}}
	server.Start()
	t.Cleanup(server.Close)
	request := "curl --silent --max-time 5 --unix-socket " + filepath.Join(folder, "socket") + " http://localhost/"
	if output, err := exec.Command("/bin/sh", "-c", request).Output(); err != nil || string(output) != "answered" {
		t.Skip("curl does not reach the socket even outside:", err)
	}
	if output, err := place.run(t, request); err == nil || strings.Contains(output, "answered") {
		t.Errorf("it reached a program outside: %q", output)
	}
}

func TestAConfinedCommandReachesItsOwnPorts(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("needs python3")
	}
	place := newSandboxed(t)
	output, err := place.run(t, `python3 -c '
import socket
server = socket.socket(); server.bind(("127.0.0.1", 0)); server.listen()
client = socket.create_connection(server.getsockname(), 5); client.close()
print("local")
outside = socket.socket(); outside.settimeout(5)
try:
    outside.connect(("192.0.2.1", 80)); print("reached")
except TimeoutError:
    print("sent")
except OSError:
    print("blocked")
'`)
	if err != nil || output != "local\nblocked\n" {
		t.Errorf("%q, %v", output, err)
	}
}

func TestAConfinedCommandCannotSignalOthers(t *testing.T) {
	place := newSandboxed(t)
	other := exec.Command("sleep", "30")
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Process.Kill(); _ = other.Wait() })
	if output, err := place.run(t, fmt.Sprintf("kill -0 %d", other.Process.Pid)); err == nil {
		t.Errorf("it signalled a process outside: %s", output)
	}
	if output, err := place.run(t, "sleep 30 & kill $!"); err != nil {
		t.Errorf("it cannot stop its own: %s, %v", output, err)
	}
}
