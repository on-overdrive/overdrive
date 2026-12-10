package dictation

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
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

// releasesAddress lists the releases of whisper.cpp, newest first. The
// tagged versions carry no files: the Windows builds hang on the pre-releases
// the project's continuous integration publishes, so "latest" answers 404.
const releasesAddress = "https://api.github.com/repos/ggml-org/whisper.cpp/releases?per_page=30"

// Names of the official Windows builds, by processor.
const (
	windowsBuildX64   = "whisper-bin-x64.zip"
	windowsBuildARM64 = "whisper-bin-win-cpu-arm64.zip"
)

// maximumReleasesSize bounds the list of releases.
const maximumReleasesSize = 16 * 1024 * 1024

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

// downloadBuild fetches the official Windows build and keeps its programs
// and libraries, flattened, in the application's folder.
func (service *Service) downloadBuild(ctx context.Context) error {
	address, err := service.findBuildAddress(ctx, windowsBuildName(runtime.GOARCH))
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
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
	return extractBuild(archive, service.programDirectory())
}

// release is the part of a GitHub release the installer reads.
type release struct {
	Draft  bool `json:"draft"`
	Assets []struct {
		Name    string `json:"name"`
		Address string `json:"browser_download_url"`
	} `json:"assets"`
}

// windowsBuildName names the build that runs on the given processor.
func windowsBuildName(architecture string) string {
	if architecture == "arm64" {
		return windowsBuildARM64
	}
	return windowsBuildX64
}

// findBuildAddress returns where the newest release that carries the named
// build downloads it from.
func (service *Service) findBuildAddress(ctx context.Context, name string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, service.releasesAddress, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := service.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("could not list the releases of whisper.cpp: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("could not list the releases of whisper.cpp: the server answered %s", response.Status)
	}
	var releases []release
	if err := json.NewDecoder(io.LimitReader(response.Body, maximumReleasesSize)).Decode(&releases); err != nil {
		return "", fmt.Errorf("could not read the releases of whisper.cpp: %w", err)
	}
	for _, candidate := range releases {
		if candidate.Draft {
			continue
		}
		for _, asset := range candidate.Assets {
			if asset.Name == name && asset.Address != "" {
				return asset.Address, nil
			}
		}
	}
	return "", fmt.Errorf("no recent release of whisper.cpp carries %s", name)
}

func extractBuild(archive []byte, directory string) error {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return fmt.Errorf("could not read the whisper.cpp archive: %w", err)
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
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
	target, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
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
