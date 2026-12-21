package dictation

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// maximumRecordingSize bounds a recording, about ten minutes of speech.
const maximumRecordingSize = 25 * 1024 * 1024

// transcriptionTimeout bounds the time whisper.cpp takes on a recording.
const transcriptionTimeout = 5 * time.Minute

// progressInterval spaces the progress events of a download.
const progressInterval = 200 * time.Millisecond

// modelsFolderPermissions lets everyone read the folder of the models.
const modelsFolderPermissions = 0o755

// annotations are what Whisper writes for sounds that are not speech, such
// as [BLANK_AUDIO] or (music).
var annotations = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)|\*[^*]*\*`)

// Service downloads Whisper models and transcribes recordings.
type Service struct {
	directory string
	publisher *eventbus.Bus
	client    *http.Client
	// findExecutable finds whisper.cpp's program; replaced in tests.
	findExecutable func() string
	// modelAddress returns where a model downloads from; replaced in tests.
	modelAddress func(identifier string) string
	// findBrew finds Homebrew; windowsBuild is the build of whisper.cpp
	// installed on Windows. Replaced in tests.
	findBrew     func() string
	windowsBuild pinnedBuild

	mutex    sync.Mutex
	download *DownloadProgress
	cancel   context.CancelFunc
	install  *InstallProgress
}

// NewService returns the dictation service, keeping models in directory.
func NewService(directory string, publisher *eventbus.Bus) *Service {
	service := &Service{
		directory:    directory,
		publisher:    publisher,
		client:       &http.Client{},
		modelAddress: func(identifier string) string { return fmt.Sprintf(modelAddress, identifier) },
		windowsBuild: windowsBuildFor(runtime.GOARCH),
		findBrew: func() string {
			path, _ := executablelookup.Find("brew")
			return path
		},
	}
	service.findExecutable = func() string {
		// The copy the application downloaded comes first.
		for _, name := range []string{"whisper-cli.exe", "whisper-cli"} {
			path := filepath.Join(service.programDirectory(), name)
			if information, err := os.Stat(path); err == nil && !information.IsDir() {
				return path
			}
		}
		for _, name := range executableNames {
			if path, err := executablelookup.Find(name); err == nil {
				return path
			}
		}
		return ""
	}
	return service
}

// Status tells whether whisper.cpp is installed and which models are.
func (service *Service) Status() Status {
	models := make([]Model, len(catalog))
	for index, model := range catalog {
		_, err := os.Stat(service.modelPath(model.Identifier))
		model.Installed = err == nil
		models[index] = model
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	var download *DownloadProgress
	if service.download != nil {
		copied := *service.download
		download = &copied
	}
	var install *InstallProgress
	if service.install != nil {
		copied := *service.install
		install = &copied
	}
	return Status{
		Executable: service.findExecutable(),
		Installer:  service.installer(),
		Install:    install,
		Models:     models,
		Download:   download,
	}
}

// DownloadModel starts downloading a model; DownloadProgressEvent tells how
// it goes. One model downloads at a time.
func (service *Service) DownloadModel(identifier string) error {
	if !known(identifier) {
		return failures.New(failures.KindInvalidInput, "this model is unknown")
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.download != nil && !service.download.Done {
		return failures.New(failures.KindConflict, "a model is already downloading")
	}
	ctx, cancel := context.WithCancel(context.Background())
	service.cancel = cancel
	service.download = &DownloadProgress{Model: identifier}
	go service.fetch(ctx, identifier)
	return nil
}

// CancelDownload stops the download in progress, if any.
func (service *Service) CancelDownload() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.cancel != nil {
		service.cancel()
	}
}

// DeleteModel removes a downloaded model.
func (service *Service) DeleteModel(identifier string) error {
	if !known(identifier) {
		return failures.New(failures.KindInvalidInput, "this model is unknown")
	}
	if err := os.Remove(service.modelPath(identifier)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("could not delete the model: %w", err)
	}
	return nil
}

func (service *Service) fetch(ctx context.Context, identifier string) {
	err := service.save(ctx, identifier)
	service.mutex.Lock()
	service.download.Done = true
	if errors.Is(err, context.Canceled) {
		service.download.Failure = "canceled"
	} else if err != nil {
		service.download.Failure = err.Error()
	}
	progress := *service.download
	service.cancel = nil
	service.mutex.Unlock()
	service.publisher.Publish(DownloadProgressEvent, progress)
}

func (service *Service) save(ctx context.Context, identifier string) error {
	if err := os.MkdirAll(service.directory, modelsFolderPermissions); err != nil {
		return fmt.Errorf("could not create the models folder: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, service.modelAddress(identifier), nil)
	if err != nil {
		return err
	}
	response, err := service.client.Do(request)
	if err != nil {
		return fmt.Errorf("could not download the model: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("could not download the model: the server answered %s", response.Status)
	}
	service.mutex.Lock()
	service.download.Total = max(response.ContentLength, 0)
	service.mutex.Unlock()

	partial := service.modelPath(identifier) + ".part"
	file, err := os.Create(partial)
	if err != nil {
		return fmt.Errorf("could not save the model: %w", err)
	}
	_, copyErr := io.Copy(file, &progressReader{reader: response.Body, service: service})
	closeErr := file.Close()
	if copyErr == nil {
		copyErr = closeErr
	}
	if copyErr != nil {
		_ = os.Remove(partial)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("could not download the model: %w", copyErr)
	}
	return os.Rename(partial, service.modelPath(identifier))
}

// progressReader counts what a download received, and tells it now and then.
type progressReader struct {
	reader   io.Reader
	service  *Service
	lastSent time.Time
}

func (counter *progressReader) Read(buffer []byte) (int, error) {
	read, err := counter.reader.Read(buffer)
	service := counter.service
	service.mutex.Lock()
	service.download.Received += int64(read)
	progress := *service.download
	service.mutex.Unlock()
	if time.Since(counter.lastSent) >= progressInterval {
		counter.lastSent = time.Now()
		service.publisher.Publish(DownloadProgressEvent, progress)
	}
	return read, err
}

// Transcribe turns a recording into text: a 16 kHz mono WAV file in base64.
// The language is a code such as "en", or "auto" to detect it.
func (service *Service) Transcribe(recording string, model string, language string) (string, error) {
	if !known(model) {
		return "", failures.New(failures.KindInvalidInput, "choose a dictation model in the settings")
	}
	if _, err := os.Stat(service.modelPath(model)); err != nil {
		return "", failures.New(failures.KindNotFound, "download the dictation model in the settings first")
	}
	executable := service.findExecutable()
	if executable == "" {
		return "", failures.New(failures.KindExecutableMissing, "install whisper.cpp to dictate")
	}
	if len(recording) > maximumRecordingSize*4/3+4 {
		return "", failures.New(failures.KindInvalidInput, "the recording is too long")
	}
	audio, err := base64.StdEncoding.DecodeString(recording)
	if err != nil || len(audio) < 44 || string(audio[:4]) != "RIFF" || string(audio[8:12]) != "WAVE" {
		return "", failures.New(failures.KindInvalidInput, "the recording is not a WAV file")
	}
	if !validLanguage(language) {
		language = "auto"
	}

	file, err := os.CreateTemp("", "overdrive-dictation-*.wav")
	if err != nil {
		return "", fmt.Errorf("could not keep the recording: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.Write(audio)
	if closeErr := file.Close(); writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		return "", fmt.Errorf("could not keep the recording: %w", writeErr)
	}

	ctx, cancel := context.WithTimeout(context.Background(), transcriptionTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, executable,
		"--model", service.modelPath(model),
		"--file", file.Name(),
		"--language", language,
		"--threads", fmt.Sprint(min(runtime.NumCPU(), 8)),
		"--no-timestamps", "--no-prints")
	process.HideConsoleWindow(command)
	var errorOutput strings.Builder
	command.Stderr = &errorOutput
	output, err := command.Output()
	if err != nil {
		detail := strings.TrimSpace(errorOutput.String())
		if len(detail) > 400 {
			detail = detail[len(detail)-400:]
		}
		return "", fmt.Errorf("whisper.cpp could not transcribe the recording: %w %s", err, detail)
	}
	return cleanTranscript(string(output)), nil
}

// cleanTranscript joins the lines whisper.cpp prints, without the notes it
// writes for silence and noises.
func cleanTranscript(output string) string {
	return strings.Join(strings.Fields(annotations.ReplaceAllString(output, " ")), " ")
}

func (service *Service) modelPath(identifier string) string {
	return filepath.Join(service.directory, "ggml-"+identifier+".bin")
}

func known(identifier string) bool {
	for _, model := range catalog {
		if model.Identifier == identifier {
			return true
		}
	}
	return false
}

var languageCode = regexp.MustCompile(`^(auto|[a-z]{2,3})$`)

func validLanguage(language string) bool {
	return languageCode.MatchString(language)
}
