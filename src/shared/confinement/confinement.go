// Package confinement starts a process that may write only to the folders it
// is given, with everything it starts. Only Windows needs it: elsewhere the
// agents bring their own sandbox.
//
// The process runs at the low integrity level of Windows, which may not
// write to anything of a higher one, as all the files of the user are; the
// folders it is given get the low level. They keep it, and every process of
// that level may write there, those of the other sandboxes included.
//
// It guards against the mistakes of a program, not against a hostile one: it
// limits neither what is read nor the network, and a service of the same user
// may act in its place.
package confinement

import (
	"errors"
	"strings"
)

// Confinement is what a confined process may write to. Every path is absolute.
type Confinement struct {
	// WritableFolders are writable with all they hold; those that are missing
	// are created.
	WritableFolders []string `json:"writableFolders"`
	// CacheFolders are writable too, but may hold so many files that Open does
	// not wait for them: until it went through one, the process only reads it.
	CacheFolders []string `json:"cacheFolders,omitempty"`
	// WritableFiles are files writable in place, outside the folders. Those
	// that do not exist are left out.
	WritableFiles []string `json:"writableFiles,omitempty"`
	// ProtectedPaths stay read only although a writable folder holds them.
	// Those that do not exist are left out.
	ProtectedPaths []string `json:"protectedPaths,omitempty"`
	// TemporaryFolder replaces the temporary folder of the user; it is created
	// when missing.
	TemporaryFolder string `json:"temporaryFolder"`
	// GitCopiesFolder keeps the copy of Git for Windows the sandboxes use, out
	// of their reach; empty leaves them the installed one.
	GitCopiesFolder string `json:"gitCopiesFolder,omitempty"`
	// GitBashVariable is the variable that tells the process where the Git
	// Bash of that copy is; empty for none.
	GitBashVariable string `json:"gitBashVariable,omitempty"`
}

var errNothingWritable = errors.New("a confined process needs a writable folder and a temporary one")

// temporaryVariables name the temporary folder for the programs of Windows
// and for those that come from Unix.
var temporaryVariables = []string{"TEMP", "TMP", "TMPDIR"}

// Environment returns the variables of a process, with its temporary folder in
// place of that of the user and its copy of Git before the installed one.
func (confinement Confinement) Environment(variables []string) []string {
	replaced := make([]string, 0, len(variables)+len(temporaryVariables))
	for _, variable := range variables {
		if name, _, _ := strings.Cut(variable, "="); !isTemporaryVariable(name) {
			replaced = append(replaced, variable)
		}
	}
	for _, name := range temporaryVariables {
		replaced = append(replaced, name+"="+confinement.TemporaryFolder)
	}
	return confinement.gitEnvironment(replaced)
}

func isTemporaryVariable(name string) bool {
	for _, temporary := range temporaryVariables {
		if strings.EqualFold(name, temporary) {
			return true
		}
	}
	return false
}

func (confinement Confinement) validate() error {
	if len(confinement.WritableFolders) == 0 || confinement.TemporaryFolder == "" {
		return errNothingWritable
	}
	return nil
}
