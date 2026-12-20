//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Flags of CreateRestrictedToken.
const (
	disableMaximumPrivilege = 0x1
	// withoutAdministrator drops the rights of an administrator.
	withoutAdministrator = 0x4
)

var createRestrictedToken = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateRestrictedToken")

// lowToken returns the token of this process at the low integrity level. With
// a refusal, it also obeys what is refused to the sandboxes.
func lowToken(refusal bool) (windows.Token, error) {
	var own windows.Token
	err := windows.OpenProcessToken(windows.CurrentProcess(),
		windows.TOKEN_DUPLICATE|windows.TOKEN_QUERY|windows.TOKEN_ASSIGN_PRIMARY|windows.TOKEN_ADJUST_DEFAULT, &own)
	if err != nil {
		return 0, fmt.Errorf("opening the token of the application: %w", err)
	}
	defer own.Close()

	user, err := own.GetTokenUser()
	if err != nil {
		return 0, fmt.Errorf("reading the user: %w", err)
	}
	restricting := []windows.SIDAndAttributes{}
	if refusal {
		if restricting, err = refusable(own, user.User.Sid); err != nil {
			return 0, err
		}
	}
	var first uintptr
	if len(restricting) > 0 {
		first = uintptr(unsafe.Pointer(&restricting[0]))
	}
	var token windows.Token
	result, _, err := createRestrictedToken.Call(uintptr(own),
		disableMaximumPrivilege|withoutAdministrator,
		0, 0, 0, 0,
		uintptr(len(restricting)), first,
		uintptr(unsafe.Pointer(&token)))
	runtime.KeepAlive(restricting)
	if result == 0 {
		return 0, fmt.Errorf("restricting the token of the sandbox: %w", err)
	}
	if err := errors.Join(lowerIntegrity(token), ownObjects(token, user.User.Sid)); err != nil {
		_ = token.Close()
		return 0, err
	}
	return token, nil
}

// refusable are the identities Windows checks a second time: all those of the
// user, which changes nothing, and the one of the sandboxes, so that what is
// refused to it is refused to the process.
func refusable(own windows.Token, user *windows.SID) ([]windows.SIDAndAttributes, error) {
	groups, err := own.GetTokenGroups()
	if err != nil {
		return nil, fmt.Errorf("reading the groups of the user: %w", err)
	}
	sandbox, err := sandboxIdentity()
	if err != nil {
		return nil, err
	}
	identities := []windows.SIDAndAttributes{{Sid: user}, {Sid: sandbox}}
	for _, group := range groups.AllGroups() {
		if group.Attributes&windows.SE_GROUP_ENABLED == 0 || group.Attributes&windows.SE_GROUP_INTEGRITY != 0 {
			continue
		}
		identity, err := group.Sid.Copy()
		if err != nil {
			return nil, err
		}
		identities = append(identities, windows.SIDAndAttributes{Sid: identity})
	}
	return identities, nil
}

func lowerIntegrity(token windows.Token) error {
	low, err := windows.CreateWellKnownSid(windows.WinLowLabelSid)
	if err != nil {
		return err
	}
	label := windows.Tokenmandatorylabel{Label: windows.SIDAndAttributes{Sid: low, Attributes: windows.SE_GROUP_INTEGRITY}}
	err = windows.SetTokenInformation(token, windows.TokenIntegrityLevel, (*byte)(unsafe.Pointer(&label)), label.Size())
	if err != nil {
		return fmt.Errorf("lowering the integrity level of the sandbox: %w", err)
	}
	return nil
}

// ownObjects gives the user the pipes and the processes the sandbox creates:
// started as an administrator, the application would give them to the
// administrators, whom the sandbox leaves.
func ownObjects(token windows.Token, user *windows.SID) error {
	system, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		return err
	}
	list, err := mergedList(nil,
		accessEntry{user, windows.GRANT_ACCESS, windows.GENERIC_ALL, windows.NO_INHERITANCE},
		accessEntry{system, windows.GRANT_ACCESS, windows.GENERIC_ALL, windows.NO_INHERITANCE})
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
