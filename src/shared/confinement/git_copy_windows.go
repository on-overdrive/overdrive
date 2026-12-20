//go:build windows

package confinement

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

const (
	gitCopyPrefix       = "git-"
	gitCopyDigestLength = 12
	partialCopyPattern  = "partial-*"
	gitCopyFolderMode   = 0o700
)

// copying keeps two agents that start together from copying Git twice.
var copying sync.Mutex

// prepareGitCopy copies Git for Windows, unless its copy is up to date. The
// programs of Git Bash share memory for the whole session of the user, by the
// path of their installation: one that runs outside the sandbox would keep
// those inside from starting. The copy belongs to the sandboxes alone, which
// cannot change it. Without Git, there is nothing to copy.
func (confinement Confinement) prepareGitCopy() error {
	if confinement.GitCopiesFolder == "" {
		return nil
	}
	source, copied, found := confinement.gitCopy()
	if !found {
		return nil
	}
	copying.Lock()
	defer copying.Unlock()
	if _, err := os.Stat(copied); err == nil {
		return nil
	}
	if err := os.MkdirAll(confinement.GitCopiesFolder, gitCopyFolderMode); err != nil {
		return fmt.Errorf("creating the folder of Git for the sandbox: %w", err)
	}
	partial, err := os.MkdirTemp(confinement.GitCopiesFolder, partialCopyPattern)
	if err != nil {
		return fmt.Errorf("creating the folder of Git for the sandbox: %w", err)
	}
	err = os.CopyFS(partial, os.DirFS(source))
	if err == nil {
		err = os.Rename(partial, copied)
	}
	if err != nil {
		_ = os.RemoveAll(partial)
		return fmt.Errorf("copying Git for the sandbox: %w", err)
	}
	confinement.removeOtherCopies(copied)
	return nil
}

// gitCopy returns the folder where Git is installed and the one of its copy,
// which changes with each version.
func (confinement Confinement) gitCopy() (string, string, bool) {
	bash, found := executablelookup.GitBash()
	if !found {
		return "", "", false
	}
	source := filepath.Dir(filepath.Dir(bash))
	digest := sha256.New()
	fmt.Fprintln(digest, source)
	for _, program := range []string{bash, filepath.Join(source, "cmd", "git.exe"), filepath.Join(source, "usr", "bin", "msys-2.0.dll")} {
		information, err := os.Stat(program)
		if err != nil {
			// A smaller Git may lack one; its absence identifies it too.
			fmt.Fprintln(digest, "missing")
			continue
		}
		fmt.Fprintln(digest, information.Size(), information.ModTime().UnixNano())
	}
	name := gitCopyPrefix + hex.EncodeToString(digest.Sum(nil))[:gitCopyDigestLength]
	return source, filepath.Join(confinement.GitCopiesFolder, name), true
}

// removeOtherCopies removes the copies of earlier versions. Windows refuses to
// rename the one an agent still uses, which stays until the next version.
func (confinement Confinement) removeOtherCopies(current string) {
	entries, err := os.ReadDir(confinement.GitCopiesFolder)
	if err != nil {
		return
	}
	for _, entry := range entries {
		path := filepath.Join(confinement.GitCopiesFolder, entry.Name())
		if path == current || !strings.HasPrefix(entry.Name(), gitCopyPrefix) {
			continue
		}
		unused := path + ".unused"
		if err := os.Rename(path, unused); err == nil || errors.Is(err, os.ErrExist) {
			_ = os.RemoveAll(unused)
		}
	}
}

// gitEnvironment puts the copy of Git before the installed one.
func (confinement Confinement) gitEnvironment(variables []string) []string {
	if confinement.GitCopiesFolder == "" {
		return variables
	}
	_, copied, found := confinement.gitCopy()
	if !found {
		return variables
	}
	changed := make([]string, 0, len(variables)+1)
	for _, variable := range variables {
		name, value, _ := strings.Cut(variable, "=")
		if strings.EqualFold(name, "PATH") {
			variable = name + "=" + filepath.Join(copied, "cmd") + string(filepath.ListSeparator) + value
		}
		if confinement.GitBashVariable == "" || !strings.EqualFold(name, confinement.GitBashVariable) {
			changed = append(changed, variable)
		}
	}
	if confinement.GitBashVariable != "" {
		changed = append(changed, confinement.GitBashVariable+"="+filepath.Join(copied, "bin", "bash.exe"))
	}
	return changed
}
