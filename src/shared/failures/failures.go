// Package failures defines errors the frontend reacts to by cause. A Failure
// serialises its kind in the error message so the frontend can read it from a
// rejected binding call.
package failures

import (
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
)

// Kind identifies the cause of a failure.
type Kind string

// Failure kinds the frontend knows.
const (
	KindNotFound          Kind = "notFound"
	KindInvalidInput      Kind = "invalidInput"
	KindConflict          Kind = "conflict"
	KindExecutableMissing Kind = "executableMissing"
	KindGitFailed         Kind = "gitFailed"
	KindUnmergedBranch    Kind = "unmergedBranch"
	// KindInUse is a file a program still uses: the same action may succeed
	// once that program is closed.
	KindInUse Kind = "inUse"
	// KindNeedsAdministrator is an action the system allows administrators only.
	KindNeedsAdministrator Kind = "needsAdministrator"
	// KindDenied is an action the user refused.
	KindDenied Kind = "denied"
	// KindPassphraseNeeded is a key that stays locked until the user types its
	// passphrase, or types the right one.
	KindPassphraseNeeded Kind = "passphraseNeeded"
	// KindHookFailed is a git hook of the project that stopped the action: the
	// user may do it again without the hooks.
	KindHookFailed Kind = "hookFailed"
	// KindSandboxUnavailable is a sandbox that does not start, so that nothing
	// of what an agent wrote ran.
	KindSandboxUnavailable Kind = "sandboxUnavailable"
)

// Failure is an error with a kind and a message meant for the user.
type Failure struct {
	Kind    Kind   `json:"kind"`
	Message string `json:"message"`
	// Details are what a program printed, for the user to read; empty for none.
	Details string `json:"details,omitempty"`
	cause   error
}

// New returns a failure without an underlying cause.
func New(kind Kind, message string) *Failure {
	return &Failure{Kind: kind, Message: message}
}

// Wrap returns a failure that keeps its cause for logs and errors.Is.
func Wrap(kind Kind, message string, cause error) *Failure {
	return &Failure{Kind: kind, Message: message, cause: cause}
}

// Error returns the failure as JSON, which the frontend parses.
func (failure *Failure) Error() string {
	encoded, err := json.Marshal(failure)
	if err != nil {
		return failure.Message
	}
	return string(encoded)
}

// LogValue has the log tell what happened rather than the JSON of the frontend.
func (failure *Failure) LogValue() slog.Value {
	if failure.Details != "" {
		return slog.StringValue(failure.Message + ": " + failure.Details)
	}
	return slog.StringValue(failure.Message)
}

// Text returns what an error says, for the user to read: the message of a
// failure takes the place of its JSON, also within the errors that wrap it.
// Text that is kept or shown comes from here rather than from Error.
func Text(err error) string {
	return withMessages(err.Error(), err)
}

func withMessages(text string, err error) string {
	if failure, found := err.(*Failure); found { //nolint:errorlint // Each error of the chain has its turn.
		text = strings.ReplaceAll(text, failure.Error(), failure.Message)
	}
	switch wrapper := err.(type) { //nolint:errorlint // The chain is walked here.
	case interface{ Unwrap() error }:
		if cause := wrapper.Unwrap(); cause != nil {
			return withMessages(text, cause)
		}
	case interface{ Unwrap() []error }:
		for _, cause := range wrapper.Unwrap() {
			text = withMessages(text, cause)
		}
	}
	return text
}

// Unwrap returns the underlying cause.
func (failure *Failure) Unwrap() error {
	return failure.cause
}

// Is reports whether err is a failure of the given kind.
func Is(err error, kind Kind) bool {
	var failure *Failure
	return errors.As(err, &failure) && failure.Kind == kind
}
