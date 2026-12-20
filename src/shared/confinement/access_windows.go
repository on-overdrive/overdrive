//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// changeRights read, write, run and delete. They leave out deleting what a
	// folder holds whatever its own rights, which would defeat the protected
	// paths, and changing the rights themselves.
	changeRights = windows.FILE_GENERIC_READ | windows.FILE_GENERIC_WRITE | windows.FILE_GENERIC_EXECUTE | windows.DELETE
	// protectedRights are those a protected path refuses.
	protectedRights = windows.FILE_WRITE_DATA | windows.FILE_APPEND_DATA | windows.FILE_WRITE_EA |
		windows.FILE_WRITE_ATTRIBUTES | fileDeleteChild | windows.DELETE | windows.WRITE_DAC | windows.WRITE_OWNER
	fileDeleteChild = 0x40

	inheritedByAll = windows.OBJECT_INHERIT_ACE | windows.CONTAINER_INHERIT_ACE
)

var errNoAccessRights = errors.New("this drive does not keep access rights, which the sandbox needs")

// accessEntry gives an identity rights on a path, or refuses them.
type accessEntry struct {
	identity    *windows.SID
	mode        windows.ACCESS_MODE
	rights      windows.ACCESS_MASK
	inheritance uint32
}

func folderEntry(identity *windows.SID) accessEntry {
	return accessEntry{identity, windows.GRANT_ACCESS, changeRights, inheritedByAll}
}

func fileEntry(identity *windows.SID) accessEntry {
	return accessEntry{identity, windows.GRANT_ACCESS, changeRights, windows.NO_INHERITANCE}
}

func protectionEntry(identity *windows.SID) accessEntry {
	return accessEntry{identity, windows.DENY_ACCESS, protectedRights, inheritedByAll}
}

// mergedList returns an access list with more entries; a nil one is empty.
func mergedList(current *windows.ACL, added ...accessEntry) (*windows.ACL, error) {
	explicit := make([]windows.EXPLICIT_ACCESS, len(added))
	for index, entry := range added {
		explicit[index] = windows.EXPLICIT_ACCESS{
			AccessPermissions: entry.rights,
			AccessMode:        entry.mode,
			Inheritance:       entry.inheritance,
			Trustee: windows.TRUSTEE{
				TrusteeForm:  windows.TRUSTEE_IS_SID,
				TrusteeType:  windows.TRUSTEE_IS_UNKNOWN,
				TrusteeValue: windows.TrusteeValueFromSID(entry.identity),
			},
		}
	}
	merged, err := windows.ACLFromEntries(explicit, current)
	// A trustee is a number to the garbage collector, not a pointer.
	runtime.KeepAlive(added)
	if err != nil {
		return nil, fmt.Errorf("adding to the access rights: %w", err)
	}
	return merged, nil
}

// addEntry adds an entry to the access rights of a path, and of all it holds,
// unless it is there: going through a large folder takes a while.
func addEntry(path string, added accessEntry) error {
	if err := requireAccessRights(path); err != nil {
		return err
	}
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("reading the access rights: %w", err)
	}
	current, _, err := descriptor.DACL()
	if err != nil {
		return fmt.Errorf("reading the access rights: %w", err)
	}
	if current == nil {
		// Without a list, everything is allowed to everyone.
		return errNoAccessRights
	}
	present, err := hasEntry(current, added)
	if err != nil || present {
		return err
	}
	updated, err := mergedList(current, added)
	if err != nil {
		return err
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, updated, nil); err != nil {
		return fmt.Errorf("changing the access rights: %w", err)
	}
	return nil
}

// hasEntry reports whether the list holds the entry itself, not inherited
// from a folder above.
func hasEntry(list *windows.ACL, wanted accessEntry) (bool, error) {
	entryType := uint8(windows.ACCESS_ALLOWED_ACE_TYPE)
	if wanted.mode == windows.DENY_ACCESS {
		entryType = windows.ACCESS_DENIED_ACE_TYPE
	}
	for index := range uint32(list.AceCount) {
		// Both types of entries have the same layout.
		var found *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(list, index, &found); err != nil {
			return false, fmt.Errorf("reading the access rights: %w", err)
		}
		if found.Header.AceType != entryType || found.Header.AceFlags&windows.INHERITED_ACE != 0 {
			continue
		}
		if found.Mask&wanted.rights == wanted.rights &&
			(*windows.SID)(unsafe.Pointer(&found.SidStart)).Equals(wanted.identity) {
			return true, nil
		}
	}
	return false, nil
}

// requireAccessRights fails on a drive, such as a FAT one, that would accept
// the access rights and forget them.
func requireAccessRights(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	var volume [windows.MAX_LONG_PATH]uint16
	if err := windows.GetVolumePathName(name, &volume[0], uint32(len(volume))); err != nil {
		return fmt.Errorf("finding the drive: %w", err)
	}
	var flags uint32
	if err := windows.GetVolumeInformation(&volume[0], nil, 0, nil, nil, &flags, nil, 0); err != nil {
		return fmt.Errorf("reading the kind of drive: %w", err)
	}
	if flags&windows.FILE_PERSISTENT_ACLS == 0 {
		return errNoAccessRights
	}
	return nil
}
