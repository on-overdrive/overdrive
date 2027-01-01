package dictation

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// Ways whisper.cpp is installed.
const (
	// InstallerHomebrew runs `brew install whisper-cpp` on macOS.
	InstallerHomebrew = "homebrew"
	// InstallerDownload downloads the official build on Windows.
	InstallerDownload = "download"
)

// InstallProgressEvent is published when the installation of whisper.cpp ends.
const InstallProgressEvent = "dictation:install-progress"

// installTimeout bounds an installation, which builds nothing but may fetch
// a few dependencies.
const installTimeout = 15 * time.Minute

// whisperRelease is the release of whisper.cpp the Windows builds come from.
// Its tagged versions carry no build for ARM processors, so this is one of
// the pre-releases its continuous integration publishes. Each build is pinned
// with its SHA-256: a build replaced or tampered with is never run.
const whisperRelease = "b5907"

// whisperDownloads is where the files of the pinned release download from.
const whisperDownloads = "https://github.com/ggml-org/whisper.cpp/releases/download/" + whisperRelease + "/"

// pinnedBuild is a build of whisper.cpp and the SHA-256 of its archive.
type pinnedBuild struct {
	Address string
	Digest  string
}

// The official Windows builds, by processor.
var (
	windowsBuildX64 = pinnedBuild{
		Address: whisperDownloads + "whisper-bin-x64.zip",
		Digest:  "ecca07b277d943e9b9f4712856a144b857271a6b333104e511e1988e80db582b",
	}
	windowsBuildARM64 = pinnedBuild{
		Address: whisperDownloads + "whisper-bin-win-cpu-arm64.zip",
		Digest:  "4e522946827dcbc517d3cd7ee8d6cfe760e8143076924ac8513622694aa3ccfd",
	}
)

// programPermissions lets everyone run the downloaded programs and read
// their folder, as an installer would.
const programPermissions = 0o755

// maximumBuildSize bounds the downloaded build.
const maximumBuildSize = 200 * 1024 * 1024

// InstallProgress tells how the installation of whisper.cpp goes.
type InstallProgress struct {
	Done bool `json:"done"`
	// Failure tells why it did not finish, with the end of what it printed.
	Failure string `json:"failure"`
}

// installer returns how this computer can install whisper.cpp, empty when
// the user has to.
func (service *Service) installer() string {
	switch runtime.GOOS {
	case "darwin":
		if service.findBrew() != "" {
			return InstallerHomebrew
		}
	case "windows":
		return InstallerDownload
	}
	return ""
}

// InstallWhisper installs whisper.cpp; InstallProgressEvent tells when it ends.
func (service *Service) InstallWhisper() error {
	method := service.installer()
	if method == "" {
		return failures.New(failures.KindExecutableMissing, "install whisper.cpp yourself on this system")
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.install != nil && !service.install.Done {
		return failures.New(failures.KindConflict, "whisper.cpp is already being installed")
	}
	service.install = &InstallProgress{}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), installTimeout)
		defer cancel()
		var err error
		if method == InstallerHomebrew {
			err = service.installWithHomebrew(ctx)
		} else {
			err = service.downloadBuild(ctx)
		}
		service.mutex.Lock()
		service.install.Done = true
		if err != nil {
			service.install.Failure = err.Error()
		}
		progress := *service.install
		service.mutex.Unlock()
		service.publisher.Publish(InstallProgressEvent, progress)
	}()
	return nil
}

func (service *Service) installWithHomebrew(ctx context.Context) error {
	command := exec.CommandContext(ctx, service.findBrew(), "install", "whisper-cpp")
	command.Env = append(os.Environ(), "PATH="+executablelookup.SearchPath(), "HOMEBREW_NO_AUTO_UPDATE=1")
	process.HideConsoleWindow(command)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("brew install whisper-cpp failed: %w\n%s", err, lastLines(string(output), 6))
	}
	return nil
}

// downloadBuild fetches the pinned Windows build, checks it, and keeps its
// programs and libraries, flattened, in the application's folder.
func (service *Service) downloadBuild(ctx context.Context) error {
	build := service.windowsBuild
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, build.Address, nil)
	if err != nil {
		return err
	}
	response, err := service.client.Do(request)
	if err != nil {
		return fmt.Errorf("could not download whisper.cpp: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("could not download whisper.cpp: the server answered %s", response.Status)
	}
	archive, err := io.ReadAll(io.LimitReader(response.Body, maximumBuildSize+1))
	if err != nil {
		return fmt.Errorf("could not download whisper.cpp: %w", err)
	}
	if len(archive) > maximumBuildSize {
		return fmt.Errorf("could not download whisper.cpp: the archive is too large")
	}
	digest := sha256.Sum256(archive)
	if hex.EncodeToString(digest[:]) != build.Digest {
		return fmt.Errorf("the downloaded whisper.cpp does not match the build this version of overdrive expects")
	}
	return extractBuild(archive, service.programDirectory())
}

// windowsBuildFor returns the build that runs on the given processor.
func windowsBuildFor(architecture string) pinnedBuild {
	if architecture == "arm64" {
		return windowsBuildARM64
	}
	return windowsBuildX64
}

func extractBuild(archive []byte, directory string) error {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return fmt.Errorf("could not read the whisper.cpp archive: %w", err)
	}
	if err := os.MkdirAll(directory, programPermissions); err != nil {
		return err
	}
	found := false
	for _, entry := range reader.File {
		name := filepath.Base(filepath.FromSlash(entry.Name))
		extension := strings.ToLower(filepath.Ext(name))
		if entry.FileInfo().IsDir() || (extension != ".exe" && extension != ".dll") {
			continue
		}
		if err := extractFile(entry, filepath.Join(directory, name)); err != nil {
			return err
		}
		if strings.EqualFold(name, "whisper-cli.exe") {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("the whisper.cpp archive holds no whisper-cli.exe")
	}
	return nil
}

func extractFile(entry *zip.File, path string) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, programPermissions)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(target, io.LimitReader(source, maximumBuildSize))
	if closeErr := target.Close(); copyErr == nil {
		copyErr = closeErr
	}
	return copyErr
}

// programDirectory holds the whisper.cpp the application downloaded.
func (service *Service) programDirectory() string {
	return filepath.Join(service.directory, "whisper.cpp")
}

func lastLines(text string, count int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > count {
		lines = lines[len(lines)-count:]
	}
	return strings.Join(lines, "\n")
}
