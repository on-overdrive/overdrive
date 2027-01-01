package sourcecontrol

import (
	"errors"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

// maximumDetails keeps the end of what a hook printed, where its failure is.
const maximumDetails = 4000

func endOf(output string) string {
	if len(output) <= maximumDetails {
		return output
	}
	return "…" + strings.ToValidUTF8(output[len(output)-maximumDetails:], "")
}

// gitFailure tells why git failed. What stopped it before or instead of git
// keeps its own kind and words: a hook, its sandbox, or a refusal.
func gitFailure(message string, err error) error {
	var hook *gitcommand.HookError
	var sandbox *gitcommand.SandboxError
	var refusal *failures.Failure
	switch {
	case errors.As(err, &hook):
		failure := failures.Wrap(failures.KindHookFailed, "the "+hook.Hook+" hook failed", err)
		failure.Details = endOf(terminaltext.Plain([]byte(hook.Output())))
		return failure
	case errors.As(err, &sandbox):
		return failures.Wrap(failures.KindSandboxUnavailable,
			"the sandbox of git could not start, so nothing ran: "+sandbox.Err.Error()+". A terminal still can do it, outside the sandbox.", err)
	case errors.As(err, &refusal):
		return err
	default:
		return failures.Wrap(failures.KindGitFailed, message, err)
	}
}

// saysWhy reports whether a failure needs no explanation from the output of
// git.
func saysWhy(err error) bool {
	return failures.Is(err, failures.KindHookFailed) || failures.Is(err, failures.KindSandboxUnavailable) || failures.Is(err, failures.KindDenied)
}
