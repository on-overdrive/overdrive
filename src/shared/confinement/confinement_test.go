package confinement

import (
	"slices"
	"testing"
)

func TestTheEnvironmentNamesOnlyTheTemporaryFolderOfTheSandbox(t *testing.T) {
	confinement := Confinement{TemporaryFolder: "/sandbox/temporary"}

	got := confinement.Environment([]string{"PATH=/bin", "Temp=/user", "TMP=/user", "TMPDIR=/user", "TEMPLATE=kept"})

	want := []string{"PATH=/bin", "TEMPLATE=kept", "TEMP=/sandbox/temporary", "TMP=/sandbox/temporary", "TMPDIR=/sandbox/temporary"}
	if !slices.Equal(got, want) {
		t.Fatalf("Environment() = %q, want %q", got, want)
	}
}

func TestAConfinementWithoutAWritableFolderFails(t *testing.T) {
	for _, confinement := range []Confinement{
		{},
		{WritableFolders: []string{"/work"}},
		{TemporaryFolder: "/temporary"},
	} {
		if _, _, err := confinement.Prepare(); err == nil {
			t.Errorf("Prepare() of %+v succeeded", confinement)
		}
	}
}
