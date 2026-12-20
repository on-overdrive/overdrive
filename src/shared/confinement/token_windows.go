//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Flags of CreateRestrictedToken.
const (
	disableMaximumPrivilege = 0x1
	// withoutAdministrator drops the rights of an administrator.
	withoutAdministrator = 0x4
	// writeRestricted checks the restricting identities for writing only.
	writeRestricted = 0x8
)

var createRestrictedToken = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateRestrictedToken")

// restrictedToken returns the token of this process, which writes only where
// both the user and one of the identities may. Everyone and the logon session
// are among them, for the pipes, the console and the null device.
func restrictedToken(identities []*windows.SID) (windows.Token, error) {
	var own windows.Token
	err := windows.OpenProcessToken(windows.CurrentProcess(),
		windows.TOKEN_DUPLICATE|windows.TOKEN_QUERY|windows.TOKEN_ASSIGN_PRIMARY|windows.TOKEN_ADJUST_DEFAULT, &own)
	if err != nil {
		return 0, fmt.Errorf("opening the token of the application: %w", err)
	}
	defer own.Close()

	everyone, err := windows.CreateWellKnownSid(windows.WinWorldSid)
	if err != nil {
		return 0, err
	}
	session, err := logonSession(own)
	if err != nil {
		return 0, err
	}
	restricting := []windows.SIDAndAttributes{{Sid: everyone}, {Sid: session}}
	for _, identity := range identities {
		restricting = append(restricting, windows.SIDAndAttributes{Sid: identity})
	}

	var token windows.Token
	result, _, err := createRestrictedToken.Call(uintptr(own),
		disableMaximumPrivilege|withoutAdministrator|writeRestricted,
		0, 0, 0, 0,
		uintptr(len(restricting)), uintptr(unsafe.Pointer(&restricting[0])),
		uintptr(unsafe.Pointer(&token)))
	if result == 0 {
		return 0, fmt.Errorf("restricting the token of the sandbox: %w", err)
	}
	// The processes of the sandbox share the first identity, and no other
	// process has it.
	if err := shareObjects(token, own, identities[0]); err != nil {
		_ = token.Close()
		return 0, err
	}
	return token, nil
}

// logonSession is the identity of the session the user opened, which the
// console and the desktop belong to.
func logonSession(token windows.Token) (*windows.SID, error) {
	groups, err := token.GetTokenGroups()
	if err != nil {
		return nil, fmt.Errorf("reading the groups of the user: %w", err)
	}
	for _, group := range groups.AllGroups() {
		if group.Attributes&windows.SE_GROUP_LOGON_ID == windows.SE_GROUP_LOGON_ID {
			return group.Sid.Copy()
		}
	}
	return nil, errors.New("the user has no logon session")
}

// shareObjects lets the processes of the sandbox write to the pipes and the
// processes they create for each other: by default only the user may, which
// the restriction refuses.
func shareObjects(token windows.Token, own windows.Token, identity *windows.SID) error {
	user, err := own.GetTokenUser()
	if err != nil {
		return fmt.Errorf("reading the user: %w", err)
	}
	system, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		return err
	}
	entries := []accessEntry{}
	for _, allowed := range []*windows.SID{user.User.Sid, system, identity} {
		entries = append(entries, accessEntry{allowed, windows.GRANT_ACCESS, windows.GENERIC_ALL, windows.NO_INHERITANCE})
	}
	list, err := mergedList(nil, entries...)
	if err != nil {
		return err
	}
	information := struct{ defaultList *windows.ACL }{list}
	err = windows.SetTokenInformation(token, windows.TokenDefaultDacl,
		(*byte)(unsafe.Pointer(&information)), uint32(unsafe.Sizeof(information)))
	if err != nil {
		return fmt.Errorf("sharing the objects of the sandbox: %w", err)
	}
	return nil
}
