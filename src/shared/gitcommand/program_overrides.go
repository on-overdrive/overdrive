package gitcommand

import (
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
)

// settingsCountVariable tells git how many settings its environment gives.
const settingsCountVariable = "GIT_CONFIG_COUNT"

// programKeys are the settings of the drivers that name a program, by section.
var programKeys = map[string][]string{
	"filter": {"clean", "smudge", "process"},
	"diff":   {"textconv", "command"},
	"merge":  {"driver"},
}

// showingCommands write the content of changes, which drivers may convert.
var showingCommands = []string{"diff", "log", "show"}

// overridePrograms makes a command read with every program of the configuration
// turned off by name, where files cannot be linked. One named between the
// listing and the read would still run.
func overridePrograms(ctx context.Context, directory string, arguments []string, position int) (invocation, error) {
	if slices.Contains(showingCommands, arguments[position]) {
		arguments = slices.Insert(slices.Clone(arguments), position+1, "--no-ext-diff", "--no-textconv")
	}
	overrides := []setting{
		{name: "core.hooksPath", value: "/dev/null"},
		{name: "core.fsmonitor", value: "false"},
		{name: "log.showSignature", value: "false"},
	}
	settings, err := readSettings(ctx, directory)
	if err != nil {
		if _, found := locateRepository(directory); found {
			return invocation{}, err
		}
	}
	turnedOff := map[string]bool{}
	for _, found := range settings {
		section, middle, _ := found.nameParts()
		driver := section + "." + middle
		if middle == "" || turnedOff[driver] {
			continue
		}
		turnedOff[driver] = true
		for _, key := range programKeys[strings.ToLower(section)] {
			overrides = append(overrides, setting{name: driver + "." + key})
		}
	}
	return invocation{arguments: arguments, environment: append(readOnlyEnvironment(), settingsEnvironment(overrides)...)}, nil
}

// overrideHooks turns off by name what a command that reads no file may run.
func overrideHooks(ctx context.Context, directory string, arguments []string) (invocation, error) {
	settings, err := readSettings(ctx, directory)
	if err != nil {
		return invocation{}, err
	}
	overrides := []setting{{name: "core.hooksPath", value: "/dev/null"}, {name: "core.fsmonitor", value: "false"}}
	for _, found := range ofRepository(settings) {
		// Recent versions of git take hooks from the configuration too.
		if section, middle, _ := found.nameParts(); strings.EqualFold(section, "hook") && middle != "" {
			overrides = append(overrides, setting{name: section + "." + middle + ".enabled", value: "false"})
		}
	}
	return invocation{arguments: arguments, environment: settingsEnvironment(overrides)}, nil
}

// settingsEnvironment gives settings to git by variables, after those it may
// already get that way. Unlike on the command line, a name may hold any
// character.
func settingsEnvironment(settings []setting) []string {
	count, err := strconv.Atoi(os.Getenv(settingsCountVariable))
	if err != nil || count < 0 {
		count = 0
	}
	environment := make([]string, 0, 2*len(settings)+1)
	for _, setting := range settings {
		index := strconv.Itoa(count)
		environment = append(environment, "GIT_CONFIG_KEY_"+index+"="+setting.name, "GIT_CONFIG_VALUE_"+index+"="+setting.value)
		count++
	}
	return append(environment, settingsCountVariable+"="+strconv.Itoa(count))
}
