package terminals

import (
	"path/filepath"
	"testing"
)

func TestAdministratorShellParametersKeepTheFolderAText(t *testing.T) {
	for folder, expected := range map[string]string{
		`C:\dev\my app`:              `-NoLogo -NoExit -Command "Set-Location -LiteralPath 'C:\dev\my app'"`,
		`C:\it's'; Remove-Item $x;'`: `-NoLogo -NoExit -Command "Set-Location -LiteralPath 'C:\it''s''; Remove-Item $x;'''"`,
		`C:\l’app`:                   `-NoLogo -NoExit -Command "Set-Location -LiteralPath 'C:\l’’app'"`,
	} {
		if parameters, err := administratorShellParameters(folder); err != nil || parameters != expected {
			t.Errorf("parameters of %s = %s, %v", folder, parameters, err)
		}
	}
	if _, err := administratorShellParameters(`C:\dev" -Command "calc`); err == nil {
		t.Error("a quotation mark was accepted")
	}
}

func TestOpenAsAdministratorRefusesAMissingFolder(t *testing.T) {
	if err := NewService(nil).OpenAsAdministrator(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("a missing folder was accepted")
	}
}
