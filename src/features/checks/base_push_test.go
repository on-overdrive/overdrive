package checks

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

// told is what a run says of the merge of a base, in a word.
func told(base Base) string {
	switch {
	case base.Result != BaseMerged:
		return "nothing"
	case base.Unconfirmed:
		return "merged, push unconfirmed"
	case base.Unpushed:
		return "merged, not pushed"
	default:
		return "merged and pushed"
	}
}

// A merge stays to push until the remote has it, and is told of once, whatever
// became of the checks that followed it.
func TestAMergeIsPushedAndToldOf(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the commands are those of a Unix shell")
	}
	const pass, fail, change, wait = ":", "exit 1", "echo new > new.txt", "sleep 60"
	const nothing, pushed, unpushed, unconfirmed = "nothing", "merged and pushed", "merged, not pushed", "merged, push unconfirmed"
	cases := map[string]struct {
		// ahead tells that the agent did not push its last commit.
		ahead bool
		first string
		// wantFirst is empty for a cancelled run, which tells nothing.
		wantFirst string
		// The second run passes with the remote, and offline before it.
		wantOffline, wantSecond string
		// afterOffline is what the run with the remote says after the offline one.
		afterOffline string
	}{
		"pushed, passes":        {false, pass, pushed, nothing, nothing, nothing},
		"pushed, fails":         {false, fail, unpushed, nothing, pushed, pushed},
		"pushed, changes files": {false, change, unpushed, nothing, pushed, pushed},
		"pushed, cancelled":     {false, wait, "", unconfirmed, pushed, pushed},
		"ahead, passes":         {true, pass, unpushed, nothing, nothing, nothing},
		"ahead, fails":          {true, fail, unpushed, nothing, nothing, nothing},
		"ahead, changes files":  {true, change, unpushed, nothing, nothing, nothing},
		"ahead, cancelled":      {true, wait, "", unconfirmed, unpushed, nothing},
	}
	for name, testCase := range cases {
		for _, offline := range []bool{false, true} {
			title := name
			if offline {
				title += ", then offline"
			}
			t.Run(title, func(t *testing.T) {
				t.Parallel()
				repository := newForked(t)
				directory := repository.directory
				if testCase.ahead {
					commitFile(t, directory, "private.txt", "not pushed\n")
				}
				before := head(t, repository.remote, "feature")
				script := filepath.Join(t.TempDir(), "checks.sh")
				service := NewService(memorySettings{})
				if err := service.Save("project", ". '"+script+"'"); err != nil {
					t.Fatal(err)
				}
				run := func(ctx context.Context, command string) (string, error) {
					if err := os.WriteFile(script, []byte(command+"\n"), 0o600); err != nil {
						t.Fatal(err)
					}
					outcome, err := Run(ctx, service, Request{
						ProjectID: "project", Directory: directory, Command: true, LatestBase: true,
						Bases: func() (Candidates, error) { return Candidates{Branches: []string{"main"}}, nil },
					})
					return told(outcome.Base), err
				}
				expect := func(step string, want string) {
					t.Helper()
					if got, err := run(context.Background(), pass); err != nil || got != want {
						t.Fatalf("%s: told %q, %v, want %q", step, got, err, want)
					}
				}

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if testCase.first == wait {
					unmerged := head(t, directory, "HEAD")
					go func() {
						for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
							if commit := (branchGit{runner: runnerOf(directory)}).commit(context.Background(), "HEAD"); commit != unmerged {
								break
							}
						}
						time.Sleep(100 * time.Millisecond)
						cancel()
					}()
				}
				first, err := run(ctx, testCase.first)
				if (err != nil) != (testCase.wantFirst == "") || err == nil && first != testCase.wantFirst {
					t.Fatalf("first run: told %q, %v, want %q", first, err, testCase.wantFirst)
				}

				if offline {
					address := gittest.Run(t, directory, "config", "remote.origin.url")
					gittest.Run(t, directory, "config", "remote.origin.url", filepath.Join(t.TempDir(), "unreachable"))
					expect("offline", testCase.wantOffline)
					gittest.Run(t, directory, "config", "remote.origin.url", address[:len(address)-1])
					expect("back online", testCase.afterOffline)
				} else {
					expect("second run", testCase.wantSecond)
				}
				expect("last run", nothing)
				want := head(t, directory, "HEAD")
				if testCase.ahead {
					want = before
				}
				if got := head(t, repository.remote, "feature"); got != want {
					t.Fatalf("the remote is at %s, want %s", got, want)
				}
			})
		}
	}
}
