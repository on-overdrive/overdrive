//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
	"golang.org/x/sys/windows"
)

const temporaryFolderMode = 0o700

// Prepare grants the paths, then returns the attributes that start a process
// confined to them, and a function to call once it started. It fails rather
// than confine less than asked.
func (confinement Confinement) Prepare() (*syscall.SysProcAttr, func(), error) {
	if err := confinement.validate(); err != nil {
		return nil, nil, err
	}
	if err := os.MkdirAll(confinement.TemporaryFolder, temporaryFolderMode); err != nil {
		return nil, nil, fmt.Errorf("creating the temporary folder of the sandbox: %w", err)
	}
	identities, err := confinement.grant()
	if err != nil {
		return nil, nil, err
	}
	token, err := restrictedToken(identities)
	if err != nil {
		return nil, nil, err
	}
	return &syscall.SysProcAttr{Token: syscall.Token(token)}, func() { _ = token.Close() }, nil
}

// grant opens the writable paths and closes the protected ones, and returns
// the identities a process needs to write there.
func (confinement Confinement) grant() ([]*windows.SID, error) {
	identities := []*windows.SID{}
	for _, folder := range confinement.folders() {
		identity, err := windows.StringToSid(identityOf(folder))
		if err != nil {
			return nil, err
		}
		if err := addEntry(folder, folderEntry(identity)); err != nil {
			return nil, fmt.Errorf("letting the sandbox write to %s: %w", folder, err)
		}
		if err := confinement.protect(folder, identity); err != nil {
			return nil, err
		}
		identities = append(identities, identity)
	}
	for _, file := range confinement.WritableFiles {
		if !exists(file) {
			continue
		}
		identity, err := windows.StringToSid(identityOf(file))
		if err != nil {
			return nil, err
		}
		if err := addEntry(file, fileEntry(identity)); err != nil {
			return nil, fmt.Errorf("letting the sandbox write to %s: %w", file, err)
		}
		identities = append(identities, identity)
	}
	return identities, nil
}

// protect keeps the protected paths of a writable folder from the processes
// that may write to it.
func (confinement Confinement) protect(folder string, identity *windows.SID) error {
	for _, path := range confinement.ProtectedPaths {
		if !pathidentity.Contains(folder, path) || !exists(path) {
			continue
		}
		if err := addEntry(path, protectionEntry(identity)); err != nil {
			return fmt.Errorf("protecting %s from the sandbox: %w", path, err)
		}
	}
	return nil
}

// exists takes a path it cannot look at for one that exists, so that granting
// it tells what is wrong.
func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}
