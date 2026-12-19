package reviews

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// identityBackupKeyPrefix keeps, by project, the git settings of its
// repository as they were before an account wrote its identity there.
const identityBackupKeyPrefix = "reviews.identity.backup."

// The git settings an account writes in the repository of a project.
const (
	gitUserNameKey   = "user.name"
	gitUserEmailKey  = "user.email"
	gitSSHCommandKey = "core.sshCommand"
)

// identityKeys are the git settings an identity owns, in the order written.
var identityKeys = []string{gitUserNameKey, gitUserEmailKey, gitSSHCommandKey}

// CommitIdentity is who the projects using an account commit as, and the
// SSH key they fetch and push with. Each part may be left empty, to keep the
// git configuration of the user for it.
type CommitIdentity struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	// SSHKey is the path of a private key; empty uses the SSH configuration.
	SSHKey string `json:"sshKey"`
}

// GitSettingChange is a value set in the repository of a project that
// choosing an account would replace.
type GitSettingChange struct {
	Key     string `json:"key"`
	Current string `json:"current"`
	Next    string `json:"next"`
}

// gitSettingValues are git settings by key; nil means the key is unset.
type gitSettingValues map[string]*string

func (identity CommitIdentity) isEmpty() bool {
	return identity == CommitIdentity{}
}

// gitSettings are the values the identity writes, by key. The parts left
// empty are absent.
func (identity CommitIdentity) gitSettings() map[string]string {
	settings := map[string]string{}
	if identity.Name != "" {
		settings[gitUserNameKey] = identity.Name
	}
	if identity.Email != "" {
		settings[gitUserEmailKey] = identity.Email
	}
	if identity.SSHKey != "" {
		settings[gitSSHCommandKey] = sshCommandWithKey(identity.SSHKey)
	}
	return settings
}

// sshCommandWithKey makes ssh offer only the key, so that a server with
// several accounts of the user does not take the first key it knows.
func sshCommandWithKey(keyPath string) string {
	return "ssh -i " + shellQuote(filepath.ToSlash(keyPath)) + " -o IdentitiesOnly=yes"
}

// shellQuote quotes a value for the shell git runs the SSH command with.
func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// cleanIdentity trims an identity and checks each part.
func cleanIdentity(identity CommitIdentity) (CommitIdentity, error) {
	cleaned := CommitIdentity{
		Name:   strings.TrimSpace(identity.Name),
		Email:  strings.TrimSpace(identity.Email),
		SSHKey: strings.TrimSpace(identity.SSHKey),
	}
	if strings.ContainsAny(cleaned.Name+cleaned.Email, "\n\r<>") {
		return CommitIdentity{}, failures.New(failures.KindInvalidInput, "the name and the email cannot hold line breaks or angle brackets")
	}
	if cleaned.Email != "" && !strings.Contains(cleaned.Email, "@") {
		return CommitIdentity{}, failures.New(failures.KindInvalidInput, "the email needs an @")
	}
	if cleaned.SSHKey == "" {
		return cleaned, nil
	}
	if home, err := os.UserHomeDir(); err == nil && (cleaned.SSHKey == "~" || strings.HasPrefix(cleaned.SSHKey, "~/")) {
		cleaned.SSHKey = filepath.Join(home, strings.TrimPrefix(cleaned.SSHKey, "~"))
	}
	if !filepath.IsAbs(cleaned.SSHKey) {
		return CommitIdentity{}, failures.New(failures.KindInvalidInput, "give the full path of the SSH key")
	}
	if strings.HasSuffix(cleaned.SSHKey, ".pub") {
		return CommitIdentity{}, failures.New(failures.KindInvalidInput, "choose the private key, not the .pub file")
	}
	if information, err := os.Stat(cleaned.SSHKey); err != nil || !information.Mode().IsRegular() {
		return CommitIdentity{}, failures.New(failures.KindInvalidInput, "the SSH key file does not exist")
	}
	return cleaned, nil
}

// savedAccountByID finds a saved account; the accounts of the command line
// tools are never found, as they have no identity.
func (store *credentialStore) savedAccountByID(accountID string) (savedAccount, bool) {
	accounts, err := store.savedAccounts()
	if err != nil {
		return savedAccount{}, false
	}
	position := slices.IndexFunc(accounts, func(account savedAccount) bool { return account.ID == accountID })
	if position < 0 {
		return savedAccount{}, false
	}
	return accounts[position], true
}

// SaveAccountIdentity sets who the projects using an account commit as, and
// writes it in the repositories of the projects that chose the account.
func (service *Service) SaveAccountIdentity(accountID string, identity CommitIdentity) error {
	cleaned, err := cleanIdentity(identity)
	if err != nil {
		return err
	}
	err = service.store.changeAccounts(func(accounts []savedAccount) ([]savedAccount, error) {
		position := slices.IndexFunc(accounts, func(account savedAccount) bool { return account.ID == accountID })
		if position < 0 {
			return nil, failures.New(failures.KindNotFound, "the account was removed")
		}
		accounts[position].Identity = cleaned
		return accounts, nil
	})
	if err != nil {
		return err
	}
	var failed []error
	for projectID := range service.projectsChoosing(accountID) {
		failed = append(failed, service.applyProjectIdentity(projectID))
	}
	return errors.Join(failed...)
}

// SuggestIdentity is the name and email the server gives for an account, to
// fill its identity.
func (service *Service) SuggestIdentity(accountID string) (CommitIdentity, error) {
	accounts, err := service.store.connections("")
	if err != nil {
		return CommitIdentity{}, err
	}
	for _, account := range accounts {
		if account.ID != accountID {
			continue
		}
		client, err := service.clientOf(account)
		if err != nil {
			return CommitIdentity{}, err
		}
		profile, err := client.profile()
		if err != nil {
			return CommitIdentity{}, fmt.Errorf("reading the profile of the account: %w", err)
		}
		return CommitIdentity{Name: profile.name, Email: profile.email}, nil
	}
	return CommitIdentity{}, failures.New(failures.KindNotFound, "the account was removed")
}

// IdentityChanges lists the values set in the repository of a project that
// choosing an account would replace, so that the user may keep them. Values
// Overdrive wrote itself are not listed.
func (service *Service) IdentityChanges(projectID string, accountID string) ([]GitSettingChange, error) {
	changes := []GitSettingChange{}
	folder := service.projects.ProjectFolders()[projectID]
	account, found := service.store.savedAccountByID(accountID)
	if folder == "" || !found {
		return changes, nil
	}
	if _, managed := service.identityBackup(projectID); managed {
		return changes, nil
	}
	local, err := localGitSettings(context.Background(), folder)
	if err != nil {
		return nil, err
	}
	for _, key := range identityKeys {
		next, writes := account.Identity.gitSettings()[key]
		if current := local[key]; writes && current != nil && *current != next {
			changes = append(changes, GitSettingChange{Key: key, Current: *current, Next: next})
		}
	}
	return changes, nil
}

// projectsChoosing are the projects that chose an account, with their folder.
func (service *Service) projectsChoosing(accountID string) map[string]string {
	choosing := map[string]string{}
	for projectID, folder := range service.projects.ProjectFolders() {
		if service.store.setting(projectAccountKeyPrefix+projectID) == accountID {
			choosing[projectID] = folder
		}
	}
	return choosing
}

// applyProjectIdentity writes in the repository of a project the identity
// of the account it chose, or puts back the values it replaced when the
// project has no account with an identity anymore.
func (service *Service) applyProjectIdentity(projectID string) error {
	folder := service.projects.ProjectFolders()[projectID]
	if folder == "" {
		return nil
	}
	account, found := service.store.savedAccountByID(service.store.setting(projectAccountKeyPrefix + projectID))
	if !found || account.Identity.isEmpty() {
		return service.restoreIdentity(projectID, folder)
	}
	return service.writeIdentity(projectID, folder, account.Identity)
}

// writeIdentity writes an identity in a repository. The values it replaces
// are kept the first time, and those of the parts it leaves empty are put
// back, as another account may have written them.
func (service *Service) writeIdentity(projectID string, folder string, identity CommitIdentity) error {
	ctx := context.Background()
	local, err := localGitSettings(ctx, folder)
	if err != nil {
		return err
	}
	backup, managed := service.identityBackup(projectID)
	if !managed {
		backup = gitSettingValues{}
		for _, key := range identityKeys {
			backup[key] = local[key]
		}
		encoded, err := json.Marshal(backup)
		if err != nil {
			return fmt.Errorf("keeping the git settings of the project: %w", err)
		}
		if err := service.store.settings.Set(identityBackupKeyPrefix+projectID, string(encoded)); err != nil {
			return fmt.Errorf("keeping the git settings of the project: %w", err)
		}
	}
	wanted := gitSettingValues{}
	for _, key := range identityKeys {
		wanted[key] = backup[key]
		if value, writes := identity.gitSettings()[key]; writes {
			wanted[key] = &value
		}
	}
	return writeGitSettings(ctx, folder, local, wanted)
}

// restoreIdentity puts back the values an identity replaced in a repository.
func (service *Service) restoreIdentity(projectID string, folder string) error {
	backup, managed := service.identityBackup(projectID)
	if !managed {
		return nil
	}
	ctx := context.Background()
	local, err := localGitSettings(ctx, folder)
	if err != nil {
		return err
	}
	if err := writeGitSettings(ctx, folder, local, backup); err != nil {
		return err
	}
	return service.store.settings.Set(identityBackupKeyPrefix+projectID, "")
}

// identityBackup is what an identity replaced in the repository of a
// project, and whether one is written there.
func (service *Service) identityBackup(projectID string) (gitSettingValues, bool) {
	raw := service.store.setting(identityBackupKeyPrefix + projectID)
	if raw == "" {
		return nil, false
	}
	backup := gitSettingValues{}
	if err := json.Unmarshal([]byte(raw), &backup); err != nil {
		return nil, false
	}
	return backup, true
}

// localGitSettings reads the identity settings of the repository itself,
// not those of the user or of the system.
func localGitSettings(ctx context.Context, folder string) (gitSettingValues, error) {
	output, err := gitcommand.NewRunner(folder).Run(ctx, "config", "--local", "--null", "--list")
	if err != nil {
		return nil, fmt.Errorf("reading the git settings of %s: %w", folder, err)
	}
	settings := gitSettingValues{}
	for entry := range strings.SplitSeq(output, "\x00") {
		name, value, _ := strings.Cut(entry, "\n")
		for _, key := range identityKeys {
			// git gives the names in lower case.
			if strings.EqualFold(name, key) {
				settings[key] = &value
			}
		}
	}
	return settings, nil
}

// writeGitSettings sets or unsets the identity settings of a repository,
// leaving alone those already right.
func writeGitSettings(ctx context.Context, folder string, local gitSettingValues, wanted gitSettingValues) error {
	runner := gitcommand.NewRunner(folder)
	for _, key := range identityKeys {
		current, value := local[key], wanted[key]
		var err error
		switch {
		case value == nil && current != nil:
			_, err = runner.Run(ctx, "config", "--local", "--unset-all", key)
		case value != nil && (current == nil || *current != *value):
			_, err = runner.Run(ctx, "config", "--local", "--replace-all", key, *value)
		}
		if err != nil {
			return fmt.Errorf("writing %s in %s: %w", key, folder, err)
		}
	}
	return nil
}

// effectiveCommitEmail is the email git commits with in a folder, whatever
// level sets it.
func effectiveCommitEmail(ctx context.Context, folder string) string {
	output, err := gitcommand.NewRunner(folder).Run(ctx, "config", "--get", gitUserEmailKey)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(output)
}
