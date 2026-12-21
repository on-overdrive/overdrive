//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Integrity labels, as Windows writes them: LW is the low level, ME the one
// of the user. NW refuses writing to the processes of a lower level, OICI
// gives the label to what is created inside.
const (
	openFolderLabel      = "(ML;OICI;NW;;;LW)"
	openFileLabel        = "(ML;;NW;;;LW)"
	protectedFolderLabel = "(ML;OICI;NW;;;ME)"
	protectedFileLabel   = "(ML;;NW;;;ME)"
	labelListPrefix      = "S:"

	// longPathPrefix lifts the limit on the length of a path.
	longPathPrefix = `\\?\`
)

var setFileSecurity = windows.NewLazySystemDLL("advapi32.dll").NewProc("SetFileSecurityW")

// openFolder gives the low level to a folder and all it holds, but the
// protected paths. The folder itself comes last: once it has the label,
// everything inside does, and what is created there later too.
func openFolder(folder string, protected []string) error {
	if err := requireAccessRights(folder); err != nil {
		return err
	}
	if labelled, err := hasLabel(folder, openFolderLabel); err != nil || labelled {
		return err
	}
	if err := allowLabelling(folder); err != nil {
		return err
	}
	labels := startWorkers()
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return skipUnreadable(entry)
		}
		if path == folder {
			return nil
		}
		if isOneOf(path, protected) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		// A link, or a junction, would open what it leads to.
		if entry.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil
		}
		if !entry.IsDir() && isProgram(path) {
			return nil
		}
		label := openFileLabel
		if entry.IsDir() {
			label = openFolderLabel
		}
		// What the user may not label, or what is gone, stays read only: the
		// sandbox only allows less.
		labels.do(func() { _ = setLabel(path, label) })
		return nil
	})
	labels.wait()
	if err != nil {
		return err
	}
	return setLabel(folder, openFolderLabel)
}

// programExtensions are those Windows starts a program from at the level of
// its file, when lower than the one of whoever starts it: a program of a
// cache, such as the Go toolchain, would no longer write outside the sandbox.
// The sandbox still runs them, without replacing them.
var programExtensions = []string{".exe", ".com", ".scr"}

func isProgram(path string) bool {
	return slices.Contains(programExtensions, strings.ToLower(filepath.Ext(path)))
}

// skipUnreadable goes on with the rest of a folder that cannot be listed.
func skipUnreadable(entry fs.DirEntry) error {
	if entry != nil && entry.IsDir() {
		return fs.SkipDir
	}
	return nil
}

func openFile(file string) error {
	if err := requireAccessRights(file); err != nil {
		return err
	}
	if err := allowLabelling(file); err != nil {
		return err
	}
	return setLabel(file, openFileLabel)
}

// protect keeps the level of the user on a path. Its folder, which the
// sandbox may write to, must not let it be deleted or renamed either.
func protect(path string) error {
	information, err := os.Stat(path)
	if err != nil {
		return err
	}
	label := protectedFileLabel
	if information.IsDir() {
		label = protectedFolderLabel
	}
	if labelled, err := hasLabel(path, label); err != nil {
		return err
	} else if !labelled {
		if err := allowLabelling(path); err != nil {
			return err
		}
		if err := labelProtected(path, label); err != nil {
			return err
		}
	}
	identity, err := sandboxIdentity()
	if err != nil {
		return err
	}
	return addEntry(filepath.Dir(path), accessEntry{identity, windows.DENY_ACCESS, fileDeleteChild, windows.NO_INHERITANCE})
}

// labelProtected labels a protected path and what it holds, which may have
// been open before.
func labelProtected(path string, label string) error {
	if label == protectedFolderLabel {
		err := filepath.WalkDir(path, func(inside string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if inside == path || entry.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				return nil
			}
			if entry.IsDir() {
				return setLabel(inside, protectedFolderLabel)
			}
			return setLabel(inside, protectedFileLabel)
		})
		if err != nil {
			return err
		}
	}
	return setLabel(path, label)
}

// allowLabelling lets the user label a path and what it holds. They always
// may in their home folder, but not in one made at the root of a drive,
// where they own the files without every right on them.
func allowLabelling(path string) error {
	name, err := windows.UTF16PtrFromString(longPath(path))
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.WRITE_OWNER,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err == nil {
		return windows.CloseHandle(handle)
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return fmt.Errorf("reading the user: %w", err)
	}
	return addEntry(path, accessEntry{user.User.Sid, windows.GRANT_ACCESS, windows.WRITE_OWNER, inheritedByAll})
}

func hasLabel(path string, label string) (bool, error) {
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.LABEL_SECURITY_INFORMATION)
	if err != nil {
		return false, fmt.Errorf("reading the integrity level: %w", err)
	}
	return strings.Contains(descriptor.String(), label), nil
}

// setLabel labels one path alone: the usual function of Windows would go
// through a folder again for each one inside it.
func setLabel(path string, label string) error {
	descriptor, err := windows.SecurityDescriptorFromString(labelListPrefix + label)
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(longPath(path))
	if err != nil {
		return err
	}
	result, _, err := setFileSecurity.Call(uintptr(unsafe.Pointer(name)),
		windows.LABEL_SECURITY_INFORMATION, uintptr(unsafe.Pointer(descriptor)))
	if result == 0 {
		return fmt.Errorf("changing the integrity level: %w", err)
	}
	return nil
}

// longPath is an absolute path on a drive, without limit on its length.
func longPath(path string) string {
	if strings.HasPrefix(path, `\\`) {
		return path
	}
	return longPathPrefix + filepath.Clean(path)
}
