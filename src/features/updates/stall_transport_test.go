package updates

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// slowServer sends parts one by one, then hangs until the client leaves when
// asked to.
func slowServer(t *testing.T, parts int, pause time.Duration, hangs bool) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		for range parts {
			_, _ = writer.Write([]byte("part"))
			writer.(http.Flusher).Flush()
			time.Sleep(pause)
		}
		if hangs {
			<-request.Context().Done()
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func download(address string, delay time.Duration) (string, error) {
	client := &http.Client{Transport: stallTransport{base: http.DefaultTransport, delay: delay}}
	response, err := client.Get(address)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	return string(content), err
}

func TestASlowDownloadOutlastsTheStallDelay(t *testing.T) {
	const delay = 500 * time.Millisecond
	started := time.Now()
	content, err := download(slowServer(t, 12, 60*time.Millisecond, false), delay)
	if err != nil || len(content) != 12*len("part") {
		t.Fatalf("content = %q, %v", content, err)
	}
	if time.Since(started) <= delay {
		t.Fatal("the download was too fast to tell")
	}
}

func TestADownloadThatStallsEnds(t *testing.T) {
	for name, parts := range map[string]int{"before the answer": 0, "midway": 2} {
		t.Run(name, func(t *testing.T) {
			_, err := download(slowServer(t, parts, 0, true), 100*time.Millisecond)
			if !errors.Is(err, errStalled) {
				t.Fatalf("error = %v, want the stall", err)
			}
		})
	}
}

func TestTheUpdaterDoesNotBoundTheWholeDownload(t *testing.T) {
	if client := newProviderClient(nil, nil, nil); client.Timeout != 0 {
		t.Fatalf("downloads are cut after %s", client.Timeout)
	}
}
