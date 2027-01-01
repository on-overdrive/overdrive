package worktrees

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	exclusionsFile = "exclude"
	exclusionsMode = 0o644
)

// excludeUnlinked adds a pattern to the exclude file of a git folder where an
// agent in a sandbox may have left links: none is followed.
func excludeUnlinked(gitDirectory string, pattern string) (err error) {
	folder, err := gitcommand.OpenFolder(gitDirectory, "info", true)
	if err != nil {
		return fmt.Errorf("opening the exclusions of git: %w", err)
	}
	defer func() { err = errors.Join(err, folder.Close()) }()
	content, err := readExclusions(folder)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(strings.Split(content, "\n"), func(line string) bool { return strings.TrimSpace(line) == pattern }) {
		return nil
	}
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return gitcommand.WriteFile(folder, exclusionsFile, strings.NewReader(content+pattern+"\n"), exclusionsMode)
}

func readExclusions(folder *os.Root) (string, error) {
	information, err := folder.Lstat(exclusionsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !information.Mode().IsRegular() {
		return "", errors.New("the exclusions of git are not in a plain file")
	}
	content, err := folder.ReadFile(exclusionsFile)
	return string(content), err
}
