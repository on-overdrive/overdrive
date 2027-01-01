package claudecode

import "testing"

func TestOneShotIsSignedInWithTheDefaultAccount(t *testing.T) {
	provider := New()
	if environment := provider.OneShot("").Environment; len(environment) != 0 {
		t.Fatalf("without accounts, the environment = %v", environment)
	}
	account := ""
	provider.UseDefaultAccount(func() string { return account })
	if environment := provider.OneShot("").Environment; len(environment) != 0 {
		t.Fatalf("with its own folder, the environment = %v", environment)
	}
	account = "/accounts/work"
	if directory := provider.OneShot("opus").Environment["CLAUDE_CONFIG_DIR"]; directory != account {
		t.Fatalf("the folder of the account = %q", directory)
	}
}
