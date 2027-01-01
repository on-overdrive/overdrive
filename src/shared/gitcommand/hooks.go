package gitcommand

import "slices"

// hooksOff makes git look for its hooks where there are none, and ask no
// program which files changed. Git for Windows reads /dev/null too.
var hooksOff = []string{"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}

// WithoutHooks returns a runner for the same directory whose commands start no
// hook. Git runs them with the rights of Overdrive, whereas a project may keep
// them among its files, as husky does, where an agent in a sandbox writes them.
//
// It does not cover the programs the configuration of git names, such as a
// filter, a merge driver or what signs the commits. An agent in a sandbox may
// have named them: the sandbox keeps its commands from changing that
// configuration, but not its editing tools, nor the configuration of a nested
// repository whose git folder has another name. ProtectReads covers them, for
// the commands that only read.
func (runner *Runner) WithoutHooks() *Runner {
	without := *runner
	without.options = slices.Concat(runner.options, hooksOff)
	return &without
}
