// Package confinement starts a process that may write only to the folders it
// is given, with everything it starts. Only Windows needs it: elsewhere the
// agents bring their own sandbox.
//
// It guards against the mistakes of a program, not against a hostile one: it
// limits neither what is read nor the network, and a service of the same user
// may act in its place.
package confinement

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

// Confinement is what a confined process may write to. Every path is absolute.
type Confinement struct {
	// WritableFolders exist already, and are writable with all they hold.
	WritableFolders []string `json:"writableFolders"`
	// WritableFiles are files writable in place, outside the folders. Those
	// that do not exist are left out.
	WritableFiles []string `json:"writableFiles,omitempty"`
	// ProtectedPaths stay read only although a writable folder holds them.
	// Those that do not exist are left out.
	ProtectedPaths []string `json:"protectedPaths,omitempty"`
	// TemporaryFolder replaces the temporary folder of the user; it is created
	// when missing.
	TemporaryFolder string `json:"temporaryFolder"`
}

var errNothingWritable = errors.New("a confined process needs a writable folder and a temporary one")

// temporaryVariables name the temporary folder for the programs of Windows
// and for those that come from Unix.
var temporaryVariables = []string{"TEMP", "TMP", "TMPDIR"}

// Environment returns the variables of a process with its temporary folder in
// place of that of the user.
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
	return replaced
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

// folders are all the folders the process may write to. The first one is its
// own, which it shares with no other process.
func (confinement Confinement) folders() []string {
	return append([]string{confinement.TemporaryFolder}, confinement.WritableFolders...)
}

// identityOf is the security identifier that stands for the right to write to
// a path, in its text form. Windows knows no account by that name: only the
// processes confined to the path carry it. It depends on the path alone, so
// granting the same folder again adds nothing to it.
func identityOf(path string) string {
	digest := sha256.Sum256([]byte("overdrive confinement " + pathidentity.Key(path)))
	part := func(position int) uint32 { return binary.LittleEndian.Uint32(digest[position*4:]) }
	return fmt.Sprintf("S-1-5-21-%d-%d-%d-%d", part(0), part(1), part(2), part(3))
}
