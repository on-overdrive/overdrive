package app

import (
	"fmt"
	"os"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// confinedProgramCommand starts this executable in the sandbox of a program, on
// Linux, to close there what the sandbox leaves open.
const confinedProgramCommand = "confined-program"

// IsConfinedProgram reports whether the first argument asks to start a program
// from inside its sandbox.
func IsConfinedProgram(argument string) bool {
	return argument == confinedProgramCommand
}

// RunConfinedProgram implements `overdrive confined-program <command>`, which
// becomes the command: it returns an exit code only when it cannot.
func RunConfinedProgram(arguments []string) int {
	fmt.Fprintln(os.Stderr, "overdrive: "+confinement.RunApart(arguments).Error())
	return 1
}
