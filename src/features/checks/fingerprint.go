package checks

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// fingerprint identifies the state of a worktree: its commit, what changed
// since, and the files git does not follow yet. Ignored files do not count.
func fingerprint(ctx context.Context, directory string) (string, error) {
	runner := gitcommand.NewRunner(directory)
	hash := sha256.New()
	for _, arguments := range [][]string{
		{"rev-parse", "HEAD"},
		{"diff", "HEAD", "--no-ext-diff", "--no-textconv", "--binary"},
	} {
		output, err := runner.Run(ctx, arguments...)
		if err != nil {
			return "", err
		}
		_, _ = io.WriteString(hash, output)
	}
	added, err := runner.Run(ctx, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return "", err
	}
	for name := range strings.SplitSeq(added, "\x00") {
		_, _ = io.WriteString(hash, "\x00"+name+"\x00")
		addContent(hash, filepath.Join(directory, filepath.FromSlash(name)))
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// addContent leaves out what is not a file or goes away meanwhile: its name
// counts already.
func addContent(hash io.Writer, path string) {
	information, err := os.Lstat(path)
	if err != nil || !information.Mode().IsRegular() {
		return
	}
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = file.Close() }()
	_, _ = io.Copy(hash, file)
}
