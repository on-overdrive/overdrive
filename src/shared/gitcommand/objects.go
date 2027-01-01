package gitcommand

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

const (
	objectsVariable = "GIT_OBJECT_DIRECTORY="
	objectsFolder   = "objects"
	// alternatesFile names another folder git reads objects from.
	alternatesFile = "objects/info/alternates"
	// objectLifetime is how long an object a read made is kept: others need it
	// just after.
	objectLifetime = time.Hour
)

// prepareObjects makes the folder where the reads write objects, as those that
// try a merge do, rather than in that of the repository, where an agent may
// have left links. Theirs are read from there, and serve for a short time.
func prepareObjects(folder string, commonDirectory string) error {
	path := filepath.Join(folder, filepath.FromSlash(alternatesFile))
	if err := os.MkdirAll(filepath.Dir(path), privateDirectoryMode); err != nil {
		return err
	}
	_ = filepath.WalkDir(filepath.Join(folder, objectsFolder), func(found string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || found == path {
			return nil
		}
		if information, err := entry.Info(); err == nil && time.Since(information.ModTime()) > objectLifetime {
			_ = os.Remove(found)
		}
		return nil
	})
	return replaceFile(path, alternateTo(commonDirectory))
}

// alternateTo is the content of that file, which takes a path between quotes.
func alternateTo(commonDirectory string) []byte {
	path := filepath.ToSlash(filepath.Join(commonDirectory, objectsFolder))
	return []byte(`"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(path) + "\"\n")
}

// objects returns such a folder where the configuration is not replaced, empty
// outside a repository.
func (configurations *ownedConfigurations) objects(directory string) (string, error) {
	layout, found := locateRepository(directory)
	if !found {
		return "", nil
	}
	digest := sha256.Sum256([]byte(pathidentity.Key(layout.commonDirectory)))
	folder := filepath.Join(configurations.folder, hex.EncodeToString(digest[:]))
	configurations.mutex.Lock()
	defer configurations.mutex.Unlock()
	return filepath.Join(folder, objectsFolder), prepareObjects(folder, layout.commonDirectory)
}
