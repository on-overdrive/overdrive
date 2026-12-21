package dictation

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func waitForInstall(t *testing.T, service *Service) InstallProgress {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if install := service.Status().Install; install != nil && install.Done {
			return *install
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the installation did not end")
	return InstallProgress{}
}

func TestInstallWithHomebrew(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Homebrew installs whisper.cpp on macOS only")
	}
	directory := t.TempDir()
	brew := filepath.Join(directory, "brew")
	arguments := filepath.Join(directory, "arguments")
	if err := os.WriteFile(brew, []byte("#!/bin/sh\necho \"$@\" > "+arguments+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	service := newTestService(t, "")
	service.findBrew = func() string { return brew }
	if service.Status().Installer != InstallerHomebrew {
		t.Fatalf("installer = %q", service.Status().Installer)
	}
	if err := service.InstallWhisper(); err != nil {
		t.Fatal(err)
	}
	if install := waitForInstall(t, service); install.Failure != "" {
		t.Fatalf("install = %+v", install)
	}
	recorded, _ := os.ReadFile(arguments)
	if strings.TrimSpace(string(recorded)) != "install whisper-cpp" {
		t.Fatalf("brew %s", recorded)
	}

	if err := os.WriteFile(brew, []byte("#!/bin/sh\necho 'Error: no bottle'\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := service.InstallWhisper(); err != nil {
		t.Fatal(err)
	}
	if install := waitForInstall(t, service); !strings.Contains(install.Failure, "no bottle") {
		t.Fatalf("install = %+v", install)
	}
}

func TestWithoutHomebrewTheUserInstalls(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	service := newTestService(t, "")
	service.findBrew = func() string { return "" }
	if service.Status().Installer != "" || service.InstallWhisper() == nil {
		t.Fatal("whisper.cpp was offered without Homebrew")
	}
}

func TestExtractBuildKeepsProgramsAndLibrariesOnly(t *testing.T) {
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for name, content := range map[string]string{
		"Release/whisper-cli.exe": "program",
		"Release/whisper.dll":     "library",
		"Release/README.md":       "notes",
		"../../escape/evil.dll":   "outside",
		"Release/samples/jfk.wav": "audio",
	} {
		file, _ := writer.Create(name)
		_, _ = file.Write([]byte(content))
	}
	_ = writer.Close()

	directory := filepath.Join(t.TempDir(), "whisper.cpp")
	if err := extractBuild(archive.Bytes(), directory); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(directory)
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if strings.Join(names, ",") != "evil.dll,whisper-cli.exe,whisper.dll" {
		t.Fatalf("extracted %v", names)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(directory), "..", "escape")); err == nil {
		t.Fatal("a file escaped the folder")
	}
	if extractBuild([]byte("not a zip"), directory) == nil {
		t.Fatal("a broken archive was accepted")
	}
}

func TestTheDownloadedProgramComesFirst(t *testing.T) {
	service := NewService(t.TempDir(), nil)
	program := filepath.Join(service.programDirectory(), "whisper-cli")
	if err := os.MkdirAll(filepath.Dir(program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(program, []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if service.findExecutable() != program {
		t.Fatalf("found %q", service.findExecutable())
	}
}

// Regression: the build was taken from whatever the newest pre-release of
// whisper.cpp carried, and run without any check.
func TestDownloadBuildRunsOnlyThePinnedArchive(t *testing.T) {
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	file, _ := writer.Create("Release/whisper-cli.exe")
	_, _ = file.Write([]byte("program"))
	_ = writer.Close()
	digest := sha256.Sum256(archive.Bytes())

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_, _ = response.Write(archive.Bytes())
	}))
	defer server.Close()
	program := func(service *Service) string {
		return filepath.Join(service.programDirectory(), "whisper-cli.exe")
	}

	tampered := newTestService(t, "")
	tampered.windowsBuild = pinnedBuild{Address: server.URL + "/build.zip", Digest: strings.Repeat("0", sha256.Size*2)}
	if tampered.downloadBuild(context.Background()) == nil {
		t.Fatal("an archive that does not match its checksum was accepted")
	}
	if _, err := os.Stat(program(tampered)); !os.IsNotExist(err) {
		t.Fatal("a program of an unchecked archive was installed")
	}

	pinned := newTestService(t, "")
	pinned.windowsBuild = pinnedBuild{Address: server.URL + "/build.zip", Digest: hex.EncodeToString(digest[:])}
	if err := pinned.downloadBuild(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(program(pinned)); err != nil {
		t.Fatal(err)
	}
}

func TestWindowsBuildFollowsTheProcessor(t *testing.T) {
	for architecture, expected := range map[string]pinnedBuild{
		"amd64": windowsBuildX64,
		"arm64": windowsBuildARM64,
	} {
		if build := windowsBuildFor(architecture); build != expected {
			t.Fatalf("%s: %v", architecture, build)
		}
	}
}

func TestPinnedBuildsCarryASHA256(t *testing.T) {
	for _, build := range []pinnedBuild{windowsBuildX64, windowsBuildARM64} {
		if decoded, err := hex.DecodeString(build.Digest); err != nil || len(decoded) != sha256.Size {
			t.Fatalf("%s has no valid SHA-256: %q", build.Address, build.Digest)
		}
	}
}
