package confinement

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	// startArgument has the test binary start a program as Overdrive does.
	startArgument = "start-apart"
	// dialArgument has it connect to an address, and dialOwnArgument to a socket
	// of its own.
	dialArgument    = "dial"
	dialOwnArgument = "dial-own"
)

func TestMain(main *testing.M) {
	if len(os.Args) > 1 {
		var err error
		switch os.Args[1] {
		case startArgument:
			err = RunApart(os.Args[2:])
		case dialArgument:
			err = dial(os.Args[2], os.Args[3])
		case dialOwnArgument:
			err = dialOwn(os.Args[2])
		default:
			os.Exit(main.Run())
		}
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(main.Run())
}

func dial(network string, address string) error {
	connection, err := net.DialTimeout(network, address, 5*time.Second)
	if err != nil {
		return err
	}
	return connection.Close()
}

func dialOwn(address string) error {
	listener, err := net.Listen("unix", address)
	if err != nil {
		return err
	}
	defer listener.Close()
	return dial("unix", address)
}

// folderInSight is a folder the sandbox shows as it is. That of the tests is in
// the temporary folder, which the sandbox replaces by its own: there, a command
// that writes outside its folders succeeds, on a file that is not the real one.
func folderInSight(t *testing.T) string {
	t.Helper()
	folder, err := os.MkdirTemp("/var/tmp", "overdrive-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	place, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(place, temporaryFolder+"/") || strings.HasPrefix(place, servicesFolder+"/") {
		t.Fatalf("the sandbox does not show %s as it is", place)
	}
	return place
}

// The temporary folder of the computer is not that of the sandbox: what a
// command writes there, by the same name, leaves the real file as it was.
func TestAConfinedCommandHasATemporaryFolderOfItsOwn(t *testing.T) {
	place := newSandboxed(t)
	outside, err := os.CreateTemp(temporaryFolder, "overdrive-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(outside.Name()) })
	_, err = outside.WriteString("outside")
	if err = errors.Join(err, outside.Close()); err != nil {
		t.Fatal(err)
	}
	if output, err := place.run(t, "cat "+outside.Name()); err == nil {
		t.Errorf("it read the real file: %q", output)
	}
	if output, err := place.run(t, "echo changed > "+outside.Name()); err != nil {
		t.Errorf("it cannot write in its temporary folder: %q, %v", output, err)
	}
	for path, want := range map[string]string{
		outside.Name(): "outside",
		filepath.Join(place.command.TemporaryFolder, filepath.Base(outside.Name())): "changed\n",
	} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s holds %q, %v", path, got, err)
		}
	}
}

// serve confines a program as one the user watches, started by this binary.
func (place sandboxed) serve(t *testing.T, arguments ...string) (string, error) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	served := place.command.Serving()
	served.Starter = []string{executable, startArgument}
	command := exec.Command(arguments[0], arguments[1:]...)
	command.Dir = place.work
	release, err := served.Apply(command)
	if err != nil {
		t.Fatal(err)
	}
	output, err := command.CombinedOutput()
	if releaseError := release(); err == nil {
		err = releaseError
	}
	return string(output), err
}

// abstractAddress is a socket without a file, as the one of an X server.
func abstractAddress(t *testing.T, name string) string {
	t.Helper()
	return fmt.Sprintf("@overdrive-test-%d-%s", os.Getpid(), name)
}

func TestAServedProgramReachesNoAbstractSocketOutside(t *testing.T) {
	place := newSandboxed(t)
	address := abstractAddress(t, "outside")
	listener, err := net.Listen("unix", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	if err := dial("unix", address); err != nil {
		t.Fatalf("nothing answers even outside: %v", err)
	}
	if !limitsAbstractSockets() {
		if os.Getenv("OVERDRIVE_REQUIRE_SANDBOX") != "" {
			t.Fatal("this system cannot close the abstract sockets")
		}
		t.Skip("this system cannot close the abstract sockets: it needs Landlock, from Linux 6.12")
	}
	if output, err := place.serve(t, starterPlace, dialArgument, "unix", address); err == nil || !strings.Contains(output, "not permitted") {
		t.Errorf("it is not kept from the socket: %q, %v", output, err)
	}
	if output, err := place.serve(t, "/bin/sh", "-c", starterPlace+" "+dialArgument+" unix "+address); err == nil {
		t.Errorf("a program it starts reached the socket: %q", output)
	}
	if output, err := place.serve(t, starterPlace, dialOwnArgument, abstractAddress(t, "own")); err != nil {
		t.Errorf("it does not reach its own socket: %q, %v", output, err)
	}
}

// The browser of the user opens what the program serves: they share their ports.
func TestAServedProgramSharesThePortsOfTheComputer(t *testing.T) {
	place := newSandboxed(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	if output, err := place.serve(t, starterPlace, dialArgument, "tcp", listener.Addr().String()); err != nil {
		t.Errorf("%q, %v", output, err)
	}
}

func TestAConfinedCommandIsNotToldOfTheSessionOfTheUser(t *testing.T) {
	place := newSandboxed(t)
	for _, variable := range sessionVariables {
		t.Setenv(variable, "told")
	}
	if output, err := place.run(t, "env"); err != nil || strings.Contains(output, "=told") {
		t.Errorf("%q, %v", output, err)
	}
	if output, err := place.serve(t, "/bin/sh", "-c", "env"); err != nil || strings.Contains(output, "=told") {
		t.Errorf("served: %q, %v", output, err)
	}
}

// What is left of a program must not type into its terminal, nor serve, once the
// run ended.
func TestWhatAServedProgramLeavesEndsWithIt(t *testing.T) {
	place := newSandboxed(t)
	if output, err := place.serve(t, "/bin/sh", "-c", "(sleep 1; echo made > late) > /dev/null 2>&1 &"); err != nil {
		t.Fatalf("%q, %v", output, err)
	}
	time.Sleep(2 * time.Second)
	if _, err := os.Stat(filepath.Join(place.work, "late")); err == nil {
		t.Error("it still ran after its end")
	}
}

// The arguments of the sandbox hold where none can start.
func TestTheSandboxOfAServedProgramNamesItsStarter(t *testing.T) {
	confined := Command{Confinement: Confinement{TemporaryFolder: "/temporary"}, Starter: []string{"/opt/overdrive", startArgument}}
	if confined.starter() != nil {
		t.Errorf("a command without the network needs no starter: %q", confined.starter())
	}
	mounts, err := confined.mounts(nil)
	if err != nil || !slices.Contains(mounts, "--unshare-net") || !slices.Contains(mounts, "--new-session") {
		t.Errorf("mounts = %q, %v", mounts, err)
	}
	served := confined.Serving()
	if !slices.Equal(served.starter(), []string{starterPlace, startArgument}) {
		t.Errorf("starter = %q", served.starter())
	}
	mounts, err = served.mounts(nil)
	if line := strings.Join(mounts, " "); err != nil || strings.Contains(line, "--unshare-net") ||
		strings.Index(line, "--ro-bind /opt/overdrive "+starterPlace) < strings.Index(line, "--tmpfs "+servicesFolder) {
		t.Errorf("mounts = %q, %v", line, err)
	}
}

func TestTheKeyOfTheDisplayIsHidden(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for named, hidden := range map[string]bool{
		// Any file stands for the key.
		"/etc/passwd": true, "/missing": false, "relative": false, "": false,
	} {
		t.Setenv(displayKeyVariable, named)
		if keys := displayKeys(); slices.Contains(keys, named) != hidden {
			t.Errorf("%q: %q", named, keys)
		}
	}
	// The sandbox has a temporary folder of its own: a mount there would leave a
	// file behind.
	key, err := os.CreateTemp(temporaryFolder, "key")
	if err != nil {
		t.Fatal(err)
	}
	_ = key.Close()
	t.Cleanup(func() { _ = os.Remove(key.Name()) })
	t.Setenv(displayKeyVariable, key.Name())
	if keys := displayKeys(); len(keys) != 0 {
		t.Errorf("keys = %q", keys)
	}
}
