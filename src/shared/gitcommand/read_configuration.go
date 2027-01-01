package gitcommand

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

const (
	privateDirectoryMode = 0o700
	privateFileMode      = 0o600
	configurationName    = "config"
	// configurationLifetime is how long a configuration serves when its file did
	// not change: the settings of the user, or a file it includes, may have.
	configurationLifetime = 10 * time.Second
	// absentRepository names a folder that never exists, for a read outside any
	// repository.
	absentRepository = "no-repository"
)

// sharedEntries are what git reads in the folder the worktrees share, besides
// its configuration and its hooks. The objects are given by a variable.
var sharedEntries = []string{"HEAD", "info", "logs", "packed-refs", "refs", "reftable", "shallow", "worktrees"}

// harmlessSettings are those the protected reads keep, without the middle part
// of their name. None names a program: what is missing here is ignored, so that
// a setting of a later git is safe until it is added.
var harmlessSettings = map[string]bool{
	"branch.merge": true, "branch.remote": true,
	"core.abbrev": true, "core.attributesfile": true, "core.autocrlf": true, "core.bigfilethreshold": true,
	"core.checkstat": true, "core.eol": true, "core.excludesfile": true, "core.filemode": true,
	"core.ignorecase": true, "core.precomposeunicode": true, "core.quotepath": true, "core.sparsecheckout": true,
	"core.sparsecheckoutcone": true, "core.symlinks": true, "core.trustctime": true, "core.untrackedcache": true,
	"diff.algorithm": true, "diff.binary": true, "diff.context": true, "diff.funcname": true,
	"diff.indentheuristic": true, "diff.interhunkcontext": true, "diff.mnemonicprefix": true, "diff.noprefix": true,
	"diff.renamelimit": true, "diff.renames": true, "diff.suppressblankempty": true, "diff.xfuncname": true,
	"extensions.objectformat": true, "extensions.refstorage": true,
	"i18n.commitencoding": true, "i18n.logoutputencoding": true,
	"log.excludedecoration": true, "log.mailmap": true,
	"mailmap.blob": true, "mailmap.file": true,
	"merge.directoryrenames": true, "merge.renamelimit": true, "merge.renames": true,
	"remote.fetch":       true,
	"status.renamelimit": true, "status.renames": true,
}

// readConfigurations keeps, for each checkout, a folder that stands for the one
// its worktrees share: it leads to the same references, but has a configuration
// of its own and no hook. Overriding the programs by name instead would leave
// out one named between the moment git lists them and the moment it reads.
type readConfigurations struct {
	folder string
	mutex  sync.Mutex
	known  map[string]knownConfiguration
}

type knownConfiguration struct {
	// source tells the state of the configuration it was made from.
	source string
	madeAt time.Time
}

func newReadConfigurations(folder string) *readConfigurations {
	return &readConfigurations{folder: folder, known: map[string]knownConfiguration{}}
}

// use makes a command read with the harmless part of the configuration.
func (configurations *readConfigurations) use(ctx context.Context, directory string, arguments []string) (invocation, error) {
	environment := append(readOnlyEnvironment(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	layout, found := locateRepository(directory)
	if !found {
		absent := filepath.Join(configurations.folder, absentRepository)
		return invocation{arguments: arguments, environment: append(environment, "GIT_DIR="+absent)}, nil
	}
	shared, err := configurations.prepare(ctx, directory, layout)
	if err != nil {
		return invocation{}, fmt.Errorf("preparing a protected read of %s: %w", directory, err)
	}
	environment = append(environment,
		"GIT_DIR="+layout.gitDirectory,
		"GIT_COMMON_DIR="+shared,
		"GIT_OBJECT_DIRECTORY="+filepath.Join(layout.commonDirectory, "objects"),
	)
	if layout.worktree != "" {
		environment = append(environment, "GIT_WORK_TREE="+layout.worktree)
	}
	// git takes the folder of the main checkout from that of its repository.
	checkout := strings.TrimSuffix(layout.commonDirectory, string(filepath.Separator)+gitEntryName)
	restore := func(output string) string { return strings.ReplaceAll(output, shared, checkout) }
	return invocation{arguments: arguments, environment: environment, restore: restore}, nil
}

// prepare returns the folder that stands for the shared one, up to date.
func (configurations *readConfigurations) prepare(ctx context.Context, directory string, layout repositoryLayout) (string, error) {
	if err := os.MkdirAll(configurations.folder, privateDirectoryMode); err != nil {
		return "", err
	}
	// git follows the links on the way in the paths it tells.
	parent, err := filepath.EvalSymlinks(configurations.folder)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(pathidentity.Key(layout.gitDirectory) + "\x00" + pathidentity.Key(layout.commonDirectory)))
	folder := filepath.Join(parent, hex.EncodeToString(digest[:]))
	file := filepath.Join(folder, configurationName)

	configurations.mutex.Lock()
	defer configurations.mutex.Unlock()
	source := stateOf(filepath.Join(layout.commonDirectory, configurationName), filepath.Join(layout.gitDirectory, "config.worktree"))
	known := configurations.known[folder]
	if _, err := os.Stat(file); err == nil && known.source == source && time.Since(known.madeAt) < configurationLifetime {
		return folder, nil
	}
	settings, err := readSettings(ctx, directory)
	if err != nil {
		return "", err
	}
	if err := linkShared(folder, layout.commonDirectory); err != nil {
		return "", err
	}
	if err := replaceFile(file, harmlessConfiguration(settings, layout.worktree == "")); err != nil {
		return "", err
	}
	configurations.known[folder] = knownConfiguration{source: source, madeAt: time.Now()}
	return folder, nil
}

// stateOf tells files apart from what they were, without reading them.
func stateOf(paths ...string) string {
	var state strings.Builder
	for _, path := range paths {
		if information, err := os.Stat(path); err == nil {
			fmt.Fprintf(&state, "%d:%d", information.Size(), information.ModTime().UnixNano())
		}
		state.WriteByte(';')
	}
	return state.String()
}

// setting is a line of a configuration.
type setting struct {
	name  string
	value string
}

// readSettings lists the configuration that holds in a folder, that of the user
// and the files it includes among them. git runs nothing to list it.
func readSettings(ctx context.Context, directory string) ([]setting, error) {
	output, err := execute(ctx, directory, nil, invocation{arguments: []string{"config", "--list", "-z"}})
	if err != nil {
		return nil, err
	}
	settings := []setting{}
	for _, entry := range strings.Split(output, "\x00") {
		if entry == "" {
			continue
		}
		name, value, given := strings.Cut(entry, "\n")
		if !given {
			value = "true"
		}
		settings = append(settings, setting{name: name, value: value})
	}
	return settings, nil
}

// nameParts splits the name of a setting: its section, the part in the middle
// if any, which may hold dots, and its key.
func (setting setting) nameParts() (section string, middle string, key string) {
	first, last := strings.Index(setting.name, "."), strings.LastIndex(setting.name, ".")
	if first < 0 {
		return setting.name, "", ""
	}
	if first < last {
		middle = setting.name[first+1 : last]
	}
	return setting.name[:first], middle, setting.name[last+1:]
}

// harmlessConfiguration writes the settings that name no program.
func harmlessConfiguration(settings []setting, bare bool) []byte {
	var content bytes.Buffer
	formatVersion := 0
	for _, setting := range settings {
		section, middle, key := setting.nameParts()
		if !harmlessSettings[strings.ToLower(section+"."+key)] || strings.ContainsAny(middle, "\n\x00") {
			continue
		}
		if strings.EqualFold(section, "extensions") {
			formatVersion = 1
		}
		content.WriteString("[" + section)
		if middle != "" {
			content.WriteString(` "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(middle) + `"`)
		}
		value := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(setting.value)
		content.WriteString("]\n\t" + key + " = \"" + value + "\"\n")
	}
	// Last, so that they hold.
	fmt.Fprintf(&content, "[core]\n\trepositoryformatversion = %d\n\tbare = %t\n\thooksPath = %s\n\tfsmonitor = false\n", formatVersion, bare, filepath.ToSlash(os.DevNull))
	return content.Bytes()
}

// linkShared makes a folder lead to what git reads in the shared one. Entries
// that do not exist are linked too: git may create them later.
func linkShared(folder string, commonDirectory string) error {
	// git wants a folder of objects there, although it does not read it.
	if err := os.MkdirAll(filepath.Join(folder, "objects"), privateDirectoryMode); err != nil {
		return err
	}
	for _, name := range sharedEntries {
		link, target := filepath.Join(folder, name), filepath.Join(commonDirectory, name)
		if current, err := os.Readlink(link); err == nil && current == target {
			continue
		}
		if err := os.RemoveAll(link); err != nil {
			return err
		}
		if err := os.Symlink(target, link); err != nil {
			return err
		}
	}
	return nil
}

// replaceFile writes a file at once: another read may be using it.
func replaceFile(path string, content []byte) error {
	if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, content) {
		return nil
	}
	temporary := path + ".new"
	if err := os.WriteFile(temporary, content, privateFileMode); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}
