package failures

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestTheTextOfAnErrorHasNoneOfItsJSON(t *testing.T) {
	failure := New(KindInvalidInput, "no “change” yet")
	for _, test := range []struct {
		problem error
		want    string
	}{
		{failure, "no “change” yet"},
		{errors.New("plain"), "plain"},
		{fmt.Errorf("reading: %w", failure), "reading: no “change” yet"},
		{fmt.Errorf("first: %w", errors.Join(failure, New(KindConflict, "other"))), "first: no “change” yet\nother"},
		{Wrap(KindGitFailed, "git failed", failure), "git failed"},
	} {
		if text := Text(test.problem); text != test.want {
			t.Errorf("text = %q, want %q", text, test.want)
		}
	}
}

func TestTheLogTellsTheMessageOfAFailure(t *testing.T) {
	var written bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&written, nil))
	failure := New(KindInvalidInput, "no remote")
	failure.Details = "fatal: origin"
	logger.Info("reading", "error", failure)
	if !strings.Contains(written.String(), `error="no remote: fatal: origin"`) {
		t.Fatalf("logged %s", written.String())
	}
}
