package workflows

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	blueprintFetchTimeout = 2 * time.Minute
	blueprintExtension    = ".json"
	// maximumBlueprintFiles bounds the reading of a repository that holds
	// much more than workflows.
	maximumBlueprintFiles = 1000
	copyNameLength        = 16
	// stagingPrefix names the folder a repository is cloned into until the
	// clone is whole.
	stagingPrefix = ".cloning-"
)

// copyOf is the folder of the copy of a repository, named after its address.
func (service *BlueprintService) copyOf(url string) string {
	sum := sha256.Sum256([]byte(url))
	return filepath.Join(service.directory, hex.EncodeToString(sum[:])[:copyNameLength])
}

// fetch brings the copy of a repository to the latest commit of its default
// branch. Nobody works in the copy: nothing is lost.
func (service *BlueprintService) fetch(url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), blueprintFetchTimeout)
	defer cancel()
	folder := service.copyOf(url)
	if _, err := os.Stat(filepath.Join(folder, ".git")); err != nil {
		return service.clone(ctx, url, folder)
	}
	runner := gitcommand.NewRunner(folder)
	if _, err := runner.Run(ctx, "fetch", "--depth", "1", "--quiet", "origin", "HEAD"); err != nil {
		return gitFailure("the repository could not be read", err)
	}
	if _, err := runner.Run(ctx, "reset", "--hard", "--quiet", "FETCH_HEAD"); err != nil {
		return gitFailure("the repository could not be read", err)
	}
	return nil
}

func (service *BlueprintService) clone(ctx context.Context, url string, folder string) error {
	if err := os.MkdirAll(service.directory, 0o755); err != nil {
		return fmt.Errorf("creating the blueprints folder: %w", err)
	}
	staging, err := os.MkdirTemp(service.directory, stagingPrefix)
	if err != nil {
		return fmt.Errorf("creating the folder of the clone: %w", err)
	}
	defer func() { _ = os.RemoveAll(staging) }()
	if _, err := gitcommand.NewRunner(service.directory).Run(ctx, "clone", "--depth", "1", "--quiet", "--", url, staging); err != nil {
		return gitFailure("the repository could not be read", err)
	}
	// What an earlier clone left without its git folder is only a copy.
	if err := os.RemoveAll(folder); err != nil {
		return fmt.Errorf("replacing the copy of the repository: %w", err)
	}
	if err := os.Rename(staging, folder); err != nil {
		return fmt.Errorf("moving the clone into place: %w", err)
	}
	return nil
}

// read returns the workflows of the copy of a repository, from any folder and
// under any name; its other JSON files are left out.
func (service *BlueprintService) read(url string) BlueprintRepository {
	repository := BlueprintRepository{URL: url, Workflows: []Workflow{}, Problems: []string{}}
	folder := service.copyOf(url)
	seen := 0
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		// A link could lead outside the repository.
		if !entry.Type().IsRegular() || !strings.EqualFold(filepath.Ext(path), blueprintExtension) {
			return nil
		}
		if seen++; seen > maximumBlueprintFiles {
			return filepath.SkipAll
		}
		content, err := readBlueprintFile(path)
		if err != nil || !isBlueprint(content) {
			return nil
		}
		workflow, err := decodeBlueprint(content)
		if err != nil {
			name, _ := filepath.Rel(folder, path)
			repository.Problems = append(repository.Problems, filepath.ToSlash(name)+": "+failures.Text(err))
			return nil
		}
		repository.Workflows = append(repository.Workflows, workflow)
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		repository.Problems = append(repository.Problems, failures.Text(err))
	}
	return repository
}

func gitFailure(message string, err error) error {
	var commandError *gitcommand.CommandError
	if errors.As(err, &commandError) && commandError.Reason() != "" {
		message += ": " + commandError.Reason()
	}
	return failures.Wrap(failures.KindGitFailed, message, err)
}
