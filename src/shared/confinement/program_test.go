//go:build darwin || linux

package confinement

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAProgramOfATerminalRunsConfined(t *testing.T) {
	place := newSandboxed(t)
	program, err := place.command.Serving().Program([]string{"/bin/sh", "-c", `echo made > "$TMPDIR/made" && cat "$TMPDIR/made"; echo changed > ../outside; echo made > ../made`}, place.work)
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(program.Arguments[0], program.Arguments[1:]...)
	command.Dir, command.Env = place.work, os.Environ()
	for name, value := range program.Environment {
		command.Env = append(command.Env, name+"="+value)
	}
	output, _ := command.CombinedOutput()
	if err := program.Release(); err != nil || !strings.HasPrefix(string(output), "made\n") {
		t.Errorf("it does not work in its folders: %q, %v", output, err)
	}
	if content, err := os.ReadFile(filepath.Join(place.root, "outside")); err != nil || string(content) != "outside" {
		t.Errorf("it changed a file outside: %q, %v", content, err)
	}
	if _, err := os.Stat(filepath.Join(place.root, "made")); err == nil {
		t.Error("it made a file outside")
	}
}

// The sandbox of a program is set in its arguments: this holds where no sandbox
// can start, as in another one.
func TestAProgramStartsWithItsSandbox(t *testing.T) {
	root := resolvedFolder(t)
	work, temporary := filepath.Join(root, "work"), filepath.Join(root, "temporary")
	makeFolders(t, work, temporary)
	command := Command{Confinement: Confinement{WritableFolders: []string{work}, TemporaryFolder: temporary}}
	program, err := command.Serving().Program([]string{"/bin/sh", "-c", "exit"}, work)
	if err != nil {
		t.Skip("no sandbox is installed here:", err)
	}
	if filepath.Base(program.Arguments[0]) != filepath.Base(sandboxProgram) || !slices.Equal(program.Arguments[len(program.Arguments)-3:], []string{"/bin/sh", "-c", "exit"}) {
		t.Errorf("arguments = %q", program.Arguments)
	}
	if program.Environment["TMPDIR"] != temporary || len(program.Environment) != len(temporaryVariables) {
		t.Errorf("environment = %v", program.Environment)
	}
	if _, err := command.Program(nil, work); err == nil {
		t.Error("it starts nothing")
	}
}

func TestAKeptTemporaryFolderGoesOnce(t *testing.T) {
	folder, _, err := MakeTemporaryFolder(filepath.Join(resolvedFolder(t), "temporary"))
	if err != nil {
		t.Fatal(err)
	}
	remove := KeepTemporaryFolder(folder)
	remove()
	remove()
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Errorf("the folder stays: %v", err)
	}
}
