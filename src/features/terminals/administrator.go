package terminals

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/elevation"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// windowsPowerShell is the shell every Windows has, in its system folder.
const windowsPowerShell = `WindowsPowerShell\v1.0\powershell.exe`

// powerShellQuotes doubles each character PowerShell takes for a single
// quote, the typographic ones included.
var powerShellQuotes = strings.NewReplacer("'", "''", "‘", "‘‘", "’", "’’", "‚", "‚‚", "‛", "‛‛")

// OpenAsAdministrator opens a PowerShell with the rights of an administrator
// in a folder, once the user let Windows do it. It gets a window of its own:
// Windows lets no pane of a program without these rights hold it.
func (service *Service) OpenAsAdministrator(workingDirectory string) error {
	information, err := os.Stat(workingDirectory)
	if err != nil || !information.IsDir() || !filepath.IsAbs(workingDirectory) {
		return failures.New(failures.KindNotFound, "the folder "+workingDirectory+" does not exist")
	}
	parameters, err := administratorShellParameters(workingDirectory)
	if err != nil {
		return err
	}
	return elevation.Run(windowsPowerShell, parameters, true)
}

// administratorShellParameters moves the shell to the folder itself: Windows
// starts elevated programs in its system folder, whatever they are told.
func administratorShellParameters(workingDirectory string) (string, error) {
	// No path of Windows holds one, and it would end the parameter.
	if strings.Contains(workingDirectory, `"`) {
		return "", failures.New(failures.KindInvalidInput, "the path of the folder holds a quotation mark")
	}
	return `-NoLogo -NoExit -Command "Set-Location -LiteralPath '` + powerShellQuotes.Replace(workingDirectory) + `'"`, nil
}
