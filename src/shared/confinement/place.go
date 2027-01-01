package confinement

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// placeOf is where a path is or would be, once the links that lead to it are
// followed: not its own, as an agent may have put it there.
func placeOf(path string) (string, error) {
	folder, name := filepath.Split(filepath.Clean(path))
	folder = filepath.Clean(folder)
	resolved, err := filepath.EvalSymlinks(folder)
	if errors.Is(err, os.ErrNotExist) && folder != path {
		resolved, err = placeOf(folder)
	}
	return filepath.Join(resolved, name), err
}

// itself is the place of a path, and what is there.
func itself(path string) (string, fs.FileInfo, error) {
	place, err := placeOf(path)
	if err != nil {
		return "", nil, err
	}
	information, err := os.Lstat(place)
	return place, information, err
}

// folderItself is the place of a folder, and fails when it is a link.
func folderItself(path string) (string, error) {
	place, information, err := itself(path)
	if err != nil {
		return "", err
	}
	if isLink(information) {
		return "", fmt.Errorf("%s is a link, which could open any folder to the sandbox", path)
	}
	if !information.IsDir() {
		return "", fmt.Errorf("%s is not a folder", path)
	}
	return place, nil
}

// isLink tells whether a path is a link, or a junction of Windows.
func isLink(information fs.FileInfo) bool {
	return information.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0
}
