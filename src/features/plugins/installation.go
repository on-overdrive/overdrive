package plugins

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// gitOperationTimeout bounds a clone or a pull of a plugin repository.
const gitOperationTimeout = 2 * time.Minute

// sourceLookupTimeout bounds reading the address a plugin was installed from.
const sourceLookupTimeout = 5 * time.Second

// installingFolderPrefix names the folder a plugin is cloned into before it
// is checked; the loader skips folders starting with a dot.
const installingFolderPrefix = ".installing-"

// folderNamePattern is what an identifier must look like to name the folder
// of an installed plugin.
var folderNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// Install clones a git repository holding a plugin into the plugins folder,
// in a folder named after its identifier, then reloads the plugins. Reference
// optionally names the branch or tag to check out.
func (service *Service) Install(repositoryURL string, reference string) ([]Description, error) {
	repositoryURL = strings.TrimSpace(repositoryURL)
	reference = strings.TrimSpace(reference)
	if repositoryURL == "" {
		return nil, failures.New(failures.KindInvalidInput, "enter the address of the repository")
	}
	if strings.HasPrefix(repositoryURL, "-") || strings.HasPrefix(reference, "-") {
		return nil, failures.New(failures.KindInvalidInput, "the address and the branch cannot start with a dash")
	}
	if err := os.MkdirAll(service.directory, 0o755); err != nil {
		return nil, fmt.Errorf("creating the plugins folder: %w", err)
	}
	staging, err := os.MkdirTemp(service.directory, installingFolderPrefix)
	if err != nil {
		return nil, fmt.Errorf("creating the installation folder: %w", err)
	}
	keepStaging := false
	defer func() {
		if !keepStaging {
			_ = os.RemoveAll(staging)
		}
	}()

	arguments := []string{"clone", "--depth", "1", "--quiet"}
	if reference != "" {
		arguments = append(arguments, "--branch", reference)
	}
	arguments = append(arguments, "--", repositoryURL, staging)
	ctx, cancel := context.WithTimeout(context.Background(), gitOperationTimeout)
	defer cancel()
	if _, err := gitcommand.NewRunner(service.directory).Run(ctx, arguments...); err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "the clone failed: "+gitReason(err), err)
	}

	manifest, err := readManifest(staging)
	if err != nil {
		return nil, failures.Wrap(failures.KindInvalidInput, "this repository holds no valid plugin: "+err.Error(), err)
	}
	if !folderNamePattern.MatchString(manifest.Identifier) {
		return nil, failures.New(failures.KindInvalidInput,
			"the plugin identifier "+manifest.Identifier+" may only hold letters, digits, dots, dashes and underscores")
	}
	if service.installed(manifest.Identifier) {
		return nil, failures.New(failures.KindConflict, "a plugin "+manifest.Identifier+" is already installed")
	}
	destination := filepath.Join(service.directory, manifest.Identifier)
	if _, err := os.Stat(destination); err == nil {
		return nil, failures.New(failures.KindConflict, destination+" already exists")
	}
	if err := os.Rename(staging, destination); err != nil {
		return nil, fmt.Errorf("moving the plugin into place: %w", err)
	}
	keepStaging = true
	service.recordVerification(manifest.Identifier, destination)
	return service.Reload(), nil
}

// Update pulls the latest commit of a plugin installed from a git
// repository, then reloads the plugins.
func (service *Service) Update(identifier string) ([]Description, error) {
	description, found := service.find(identifier)
	if !found {
		return nil, failures.New(failures.KindNotFound, "no plugin "+identifier+" is installed")
	}
	if description.Source == "" {
		return nil, failures.New(failures.KindInvalidInput, description.Name+" was not installed from a git repository")
	}
	ctx, cancel := context.WithTimeout(context.Background(), gitOperationTimeout)
	defer cancel()
	if _, err := gitcommand.NewRunner(description.Directory).Run(ctx, "pull", "--ff-only", "--quiet"); err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "the update failed: "+gitReason(err), err)
	}
	service.recordVerification(identifier, description.Directory)
	return service.Reload(), nil
}

// Uninstall deletes the folder of a plugin, then reloads the plugins.
func (service *Service) Uninstall(identifier string) ([]Description, error) {
	description, found := service.find(identifier)
	if !found {
		return nil, failures.New(failures.KindNotFound, "no plugin "+identifier+" is installed")
	}
	if filepath.Dir(filepath.Clean(description.Directory)) != filepath.Clean(service.directory) {
		return nil, failures.New(failures.KindInvalidInput, description.Directory+" is not in the plugins folder")
	}
	if err := os.RemoveAll(description.Directory); err != nil {
		return nil, fmt.Errorf("deleting %s: %w", description.Directory, err)
	}
	// Another plugin installed later under the same identifier starts with
	// no permission and no stored value.
	if err := service.forgetPlugin(identifier); err != nil {
		return nil, err
	}
	return service.Reload(), nil
}

func (service *Service) find(identifier string) (Description, bool) {
	for _, description := range service.List() {
		if description.Identifier == identifier {
			return description, true
		}
	}
	return Description{}, false
}

func (service *Service) installed(identifier string) bool {
	_, found := service.find(identifier)
	return found
}

// sourceOf returns the address a plugin folder was cloned from, or nothing
// when it is not a git repository of its own.
func sourceOf(directory string) string {
	if _, err := os.Stat(filepath.Join(directory, ".git")); err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), sourceLookupTimeout)
	defer cancel()
	output, err := gitcommand.NewRunner(directory).Run(ctx, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(output)
}

// gitReason returns what git said went wrong, for the user.
func gitReason(err error) string {
	var commandError *gitcommand.CommandError
	if errors.As(err, &commandError) {
		if reason := commandError.Reason(); reason != "" {
			return reason
		}
	}
	return err.Error()
}
