package dictation

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

func newTestService(t *testing.T, executable string) *Service {
	t.Helper()
	service := NewService(t.TempDir(), eventbus.New())
	service.findExecutable = func() string { return executable }
	return service
}

func waitForDownload(t *testing.T, service *Service) DownloadProgress {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if download := service.Status().Download; download != nil && download.Done {
			return *download
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the download did not end")
	return DownloadProgress{}
}

func TestCleanTranscriptDropsNoiseNotes(t *testing.T) {
	output := "\n [BLANK_AUDIO]\n Fix the login\n redirect, please. (keyboard clicking)\n"
	if got := cleanTranscript(output); got != "Fix the login redirect, please." {
		t.Fatalf("transcript = %q", got)
	}
}

func TestDownloadModelSavesItAndReportsProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/ggml-tiny.bin" {
			http.NotFound(writer, request)
			return
		}
		writer.Header().Set("Content-Length", "11")
		_, _ = writer.Write([]byte("model bytes"))
	}))
	defer server.Close()
	service := newTestService(t, "")
	service.modelAddress = func(identifier string) string { return server.URL + "/ggml-" + identifier + ".bin" }
	var events atomic.Int32
	service.publisher.Subscribe(DownloadProgressEvent, func(eventbus.Event) { events.Add(1) })

	if err := service.DownloadModel("tiny"); err != nil {
		t.Fatal(err)
	}
	download := waitForDownload(t, service)
	if download.Failure != "" || download.Received != 11 || download.Total != 11 || events.Load() == 0 {
		t.Fatalf("download = %+v, events = %d", download, events.Load())
	}
	if !service.Status().Models[0].Installed {
		t.Fatal("the tiny model is not installed")
	}
	if err := service.DeleteModel("tiny"); err != nil || service.Status().Models[0].Installed {
		t.Fatalf("delete: %v", err)
	}
	if err := service.DownloadModel("huge"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("unknown model: %v", err)
	}
}

func TestFailedDownloadLeavesNothing(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	service := newTestService(t, "")
	service.modelAddress = func(string) string { return server.URL + "/missing" }
	if err := service.DownloadModel("base"); err != nil {
		t.Fatal(err)
	}
	if download := waitForDownload(t, service); !strings.Contains(download.Failure, "404") {
		t.Fatalf("download = %+v", download)
	}
	entries, _ := os.ReadDir(service.directory)
	if len(entries) != 0 {
		t.Fatalf("left %v", entries)
	}
}

func wav() string {
	header := append([]byte("RIFF\x24\x00\x00\x00WAVE"), make([]byte, 32)...)
	return base64.StdEncoding.EncodeToString(header)
}

func TestTranscribeRunsWhisper(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for whisper.cpp is a shell script")
	}
	directory := t.TempDir()
	arguments := filepath.Join(directory, "arguments")
	executable := filepath.Join(directory, "whisper-cli")
	script := "#!/bin/sh\necho \"$@\" > " + arguments + "\nprintf ' [BLANK_AUDIO]\\n Hello there.\\n'\n"
	if err := os.WriteFile(executable, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	service := newTestService(t, executable)

	if _, err := service.Transcribe(wav(), "base", "en"); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("without the model: %v", err)
	}
	if err := os.WriteFile(service.modelPath("base"), []byte("model"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Transcribe(base64.StdEncoding.EncodeToString([]byte("not audio")), "base", "en"); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("not a WAV: %v", err)
	}
	text, err := service.Transcribe(wav(), "base", "fr; rm -rf /")
	if err != nil || text != "Hello there." {
		t.Fatalf("text = %q, %v", text, err)
	}
	recorded, _ := os.ReadFile(arguments)
	if !strings.Contains(string(recorded), "--language auto") || !strings.Contains(string(recorded), "ggml-base.bin") {
		t.Fatalf("arguments = %s", recorded)
	}

	service.findExecutable = func() string { return "" }
	if _, err := service.Transcribe(wav(), "base", "en"); !failures.Is(err, failures.KindExecutableMissing) {
		t.Fatalf("without whisper.cpp: %v", err)
	}
}
