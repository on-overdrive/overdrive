package gitcommand

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// carry brings to the repository what a command wrote in the one of Overdrive:
// the objects, then the references, then the settings of the branches. All of
// it goes through the sandbox, which starts only when there is something.
func (own *ownRepository) carry(ctx context.Context, reason string) error {
	shallow, err := readRegular(filepath.Join(own.folder, "shallow"))
	if err != nil {
		return err
	}
	if !bytes.Equal(shallow, own.shallow) {
		return errors.New("what a shallow repository lacks cannot be changed where an agent in a sandbox could write")
	}
	if err := own.carryPacks(ctx); err != nil {
		return err
	}
	if err := own.carryReferences(ctx, reason); err != nil {
		return err
	}
	after, err := own.branchSettings(ctx)
	if err != nil {
		return err
	}
	return own.carryBranches(ctx, after)
}

// carryPacks has the sandbox write the packs again from what it is sent.
func (own *ownRepository) carryPacks(ctx context.Context) error {
	packs, err := filepath.Glob(filepath.Join(own.folder, "objects", "pack", "*.pack"))
	if err != nil {
		return err
	}
	for _, path := range packs {
		if err := own.carryPack(ctx, path); err != nil {
			return err
		}
	}
	return nil
}

func (own *ownRepository) carryPack(ctx context.Context, path string) error {
	pack, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = pack.Close() }()
	arguments := []string{"index-pack", "--stdin"}
	// In a partial clone, the remote is known to have what such a pack lacks.
	if _, err := os.Stat(strings.TrimSuffix(path, ".pack") + ".promisor"); err == nil {
		arguments = append(arguments, "--promisor")
	}
	_, err = own.protection.confinedWithoutHooks(ctx, own.runner, pack, arguments...)
	return err
}

// remoteReferences are only copies of what the remotes have: the last one read
// holds, whatever was there.
const remoteReferences = "refs/remotes/"

func (own *ownRepository) carryReferences(ctx context.Context, reason string) error {
	listed, err := own.git(ctx, nil, nil, "for-each-ref", "--format="+referenceFormat)
	if err != nil {
		return err
	}
	after := parseReferences(listed)
	// The deletions first: a name may be a folder of another one.
	var deletions, changes strings.Builder
	links := [][]string{}
	for _, name := range sortedNames(own.references) {
		before := own.references[name]
		if _, kept := after[name]; kept || before.target != "" && before.object == "" {
			continue
		}
		deletions.WriteString("delete " + name)
		if before.target == "" && !strings.HasPrefix(name, remoteReferences) {
			deletions.WriteString(" " + before.object)
		}
		deletions.WriteString("\n")
	}
	for _, name := range sortedNames(after) {
		now, before := after[name], own.references[name]
		if now.object == before.object && now.target == before.target || now.target != "" && now.target == before.target {
			continue
		}
		if before.checkout != "" {
			return failures.New(failures.KindDenied, name+" is checked out in "+before.checkout+": it cannot change from outside")
		}
		if now.target != "" {
			links = append(links, []string{"symbolic-ref", "-m", reason, name, now.target})
			continue
		}
		changes.WriteString("update " + name + " " + now.object)
		if !strings.HasPrefix(name, remoteReferences) {
			changes.WriteString(" " + expectedObject(before.object, now.object))
		}
		changes.WriteString("\n")
	}
	for _, transaction := range []string{deletions.String(), changes.String()} {
		if transaction == "" {
			continue
		}
		if _, err := own.protection.confinedWithoutHooks(ctx, own.runner, strings.NewReader(transaction),
			"update-ref", "-m", reason, "--no-deref", "--stdin"); err != nil {
			return err
		}
	}
	for _, link := range links {
		if _, err := own.protection.confinedWithoutHooks(ctx, own.runner, nil, link...); err != nil {
			return err
		}
	}
	return nil
}

// expectedObject is how git writes what a reference leads to before a change:
// zeros, as long as a name, when it is not there.
func expectedObject(before string, now string) string {
	if before != "" {
		return before
	}
	return strings.Repeat(zeroObject, len(now))
}

// carryBranches makes the same changes in the configuration of the repository,
// one setting at a time: what was left out of the copy stays.
func (own *ownRepository) carryBranches(ctx context.Context, after map[string][]setting) error {
	change := func(arguments ...string) error {
		arguments = append([]string{"config", "--local"}, arguments...)
		if !linksFiles {
			// The sandbox protects that file there, which no link can replace.
			_, err := execute(ctx, own.directory, nil, invocation{arguments: arguments})
			return err
		}
		_, err := own.protection.confinedWithoutHooks(ctx, own.runner, nil, arguments...)
		return err
	}
	for branch, settings := range own.branches {
		if slices.Equal(settings, after[branch]) {
			continue
		}
		for _, each := range settings {
			if !slices.ContainsFunc(after[branch], func(other setting) bool { return other.name == each.name }) {
				// Missing already when another git removed it meanwhile.
				_ = change("--unset-all", each.name)
			}
		}
	}
	for branch, settings := range after {
		if slices.Equal(settings, own.branches[branch]) {
			continue
		}
		for index, each := range settings {
			first := !slices.ContainsFunc(settings[:index], func(other setting) bool { return other.name == each.name })
			arguments := []string{"--add", each.name, each.value}
			if first {
				arguments = []string{"--replace-all", each.name, each.value}
			}
			if err := change(arguments...); err != nil {
				return err
			}
		}
	}
	return nil
}
