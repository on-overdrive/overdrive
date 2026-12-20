package confinement

import (
	"regexp"
	"slices"
	"testing"
)

func TestEachPathHasItsOwnStableIdentity(t *testing.T) {
	first, second := identityOf("/work/first"), identityOf("/work/second")
	if first == second {
		t.Fatal("two folders share an identity")
	}
	if first != identityOf("/work/other/../first") {
		t.Fatal("the same folder written twice has two identities")
	}
	if !regexp.MustCompile(`^S-1-5-21(-\d+){4}$`).MatchString(first) {
		t.Fatalf("identity = %q, not a security identifier", first)
	}
}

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
