package terminals

import "github.com/overdrive-app/overdrive/src/shared/executablelookup"

// Shell is a shell installed on this computer that a terminal can open.
type Shell struct {
	Identifier  string `json:"identifier"`
	DisplayName string `json:"displayName"`
}

// shellDefinition knows how to find a shell and start it.
type shellDefinition struct {
	Shell
	locate      func() (string, bool)
	arguments   []string
	environment map[string]string
}

func executableNamed(name string) func() (string, bool) {
	return func() (string, bool) {
		path, err := executablelookup.Find(name)
		return path, err == nil
	}
}

// installedShells lists the shells found on this computer, in the order of
// their definitions.
func installedShells() []Shell {
	shells := []Shell{}
	for _, definition := range shellDefinitions() {
		if _, found := definition.locate(); found {
			shells = append(shells, definition.Shell)
		}
	}
	return shells
}

// shellCommand is the command and environment that start a shell; an empty
// or missing shell gives no command, which starts the default shell.
func shellCommand(identifier string) ([]string, map[string]string) {
	for _, definition := range shellDefinitions() {
		if definition.Identifier != identifier {
			continue
		}
		path, found := definition.locate()
		if !found {
			return nil, nil
		}
		return append([]string{path}, definition.arguments...), definition.environment
	}
	return nil, nil
}
