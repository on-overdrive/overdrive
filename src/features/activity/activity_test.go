package activity

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
)

type fakeSources struct {
	folders  map[string]string
	sessions []SessionCount
	forges   []ForgeReading
	// asked holds the moment each forge was last read from.
	asked map[string]time.Time
}

func (fake *fakeSources) ProjectFolders() map[string]string      { return fake.folders }
func (fake *fakeSources) SessionCounts() ([]SessionCount, error) { return fake.sessions, nil }
func (fake *fakeSources) AuthoredPullRequests(since func(string) time.Time) []ForgeReading {
	for _, reading := range fake.forges {
		fake.asked[reading.Forge] = since(reading.Forge)
	}
	return fake.forges
}

var noon = time.Date(2026, 12, 13, 12, 0, 0, 0, time.Local)

func newTestService(t *testing.T) (*Service, *fakeSources) {
	t.Helper()
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	fake := &fakeSources{folders: map[string]string{}, asked: map[string]time.Time{}}
	service := NewService(NewRepository(connection), fake, fake, fake)
	service.now = func() time.Time { return noon }
	return service, fake
}

func refresh(t *testing.T, service *Service) (map[string]Day, []string) {
	t.Helper()
	history, err := service.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	days := map[string]Day{}
	for _, day := range history.Days {
		days[day.Day] = day
	}
	return days, history.Problems
}

func commit(t *testing.T, folder string, at time.Time, author string) {
	t.Helper()
	t.Setenv("GIT_COMMITTER_DATE", at.Format(time.RFC3339))
	gittest.Run(t, folder, "add", "--all")
	gittest.Run(t, folder, "commit", "--message", "work", "--date", at.Format(time.RFC3339), "--author", author)
}

func seconds(moment time.Time) string { return strconv.FormatInt(moment.Unix(), 10) }

func TestParseCommits(t *testing.T) {
	first := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	log := "\x01" + seconds(first) + "\n\n10\t2\tmain.go\n-\t-\tlogo.png\n900\t800\tfrontend/package-lock.json\n" +
		"\x01" + seconds(first.Add(time.Hour)) + "\n\n1\t1\tsrc/{old => new}/main.go\n" +
		"\x01" + seconds(first.AddDate(0, 0, 1)) + "\n"
	days := parseCommits(log)
	if got := *days["2026-12-01"]; got != (Day{Day: "2026-12-01", Commits: 2, LinesAdded: 11, LinesRemoved: 3}) {
		t.Errorf("first day = %+v", got)
	}
	if got := *days["2026-12-02"]; got != (Day{Day: "2026-12-02", Commits: 1}) {
		t.Errorf("a commit without a file = %+v", got)
	}
}

func TestRefreshCountsTheCommitsOfTheUserOnce(t *testing.T) {
	service, fake := newTestService(t)
	folder := gittest.NewRepository(t)
	gittest.Run(t, folder, "config", "user.email", "ada@example.com")
	yesterday := noon.AddDate(0, 0, -1)
	gittest.Run(t, folder, "switch", "--create", "feature")
	gittest.WriteFile(t, folder, "main.go", "one\ntwo\n")
	commit(t, folder, yesterday, "Ada <ada@example.com>")
	gittest.WriteFile(t, folder, "other.go", "one\n")
	commit(t, folder, yesterday, "Bob <bob@example.com>")
	worktree := filepath.Join(t.TempDir(), "linked")
	gittest.Run(t, folder, "worktree", "add", worktree, "main")
	fake.folders = map[string]string{"one": folder, "two": worktree, "gone": filepath.Join(folder, "missing")}

	want := Day{Day: "2026-12-12", Commits: 1, LinesAdded: 2}
	days, problems := refresh(t, service)
	if days["2026-12-12"] != want || len(problems) != 0 {
		t.Fatalf("days = %+v, problems = %v", days, problems)
	}

	// The work stays counted once its branch is deleted.
	gittest.Run(t, folder, "switch", "--detach", "main")
	gittest.Run(t, folder, "branch", "--delete", "--force", "feature")
	if days, _ := refresh(t, service); days["2026-12-12"] != want {
		t.Errorf("after deleting the branch, days = %+v", days)
	}
}

func TestRefreshReadsAnEmptyRepository(t *testing.T) {
	service, fake := newTestService(t)
	folder := t.TempDir()
	gittest.Run(t, folder, "init")
	gittest.Run(t, folder, "config", "user.email", "ada@example.com")
	fake.folders = map[string]string{"empty": folder}
	if days, problems := refresh(t, service); len(days) != 0 || len(problems) != 0 {
		t.Errorf("days = %+v, problems = %v", days, problems)
	}
}

func TestRefreshKeepsTheLargerCountOfEachSource(t *testing.T) {
	service, fake := newTestService(t)
	fake.sessions = []SessionCount{{Source: "claude-code", Day: "2026-12-10", Count: 4}, {Source: "other-agents", Day: "2026-12-10", Count: 2}}
	refresh(t, service)
	// The sessions of a deleted task are gone, others came.
	fake.sessions = []SessionCount{{Source: "claude-code", Day: "2026-12-10", Count: 5}}
	if days, _ := refresh(t, service); days["2026-12-10"].Sessions != 7 {
		t.Errorf("sessions = %d, want 7", days["2026-12-10"].Sessions)
	}
}

func TestRefreshCountsPullRequests(t *testing.T) {
	service, fake := newTestService(t)
	opened := noon.AddDate(0, 0, -3)
	fake.forges = []ForgeReading{
		{Forge: "github:github.com", PullRequests: []PullRequest{{OpenedAt: opened, MergedAt: noon}, {OpenedAt: opened}}},
		{Forge: "gitlab:gitlab.com", Err: errors.New("GitLab cannot be reached")},
	}
	days, problems := refresh(t, service)
	if days["2026-12-10"].PullRequestsOpened != 2 || days["2026-12-10"].PullRequestsMerged != 0 || days["2026-12-13"].PullRequestsMerged != 1 {
		t.Errorf("days = %+v", days)
	}
	if len(problems) != 1 || problems[0] != "GitLab cannot be reached" {
		t.Errorf("problems = %v", problems)
	}

	// A forge read whole is read from a week before; the other one from the start.
	refresh(t, service)
	midnight := time.Date(2026, 12, 13, 0, 0, 0, 0, time.Local)
	if want := midnight.AddDate(0, 0, -overlapDays); !fake.asked["github:github.com"].Equal(want) {
		t.Errorf("GitHub read since %v, want %v", fake.asked["github:github.com"], want)
	}
	if want := midnight.AddDate(0, 0, -firstReadingDays); !fake.asked["gitlab:gitlab.com"].Equal(want) {
		t.Errorf("GitLab read since %v, want %v", fake.asked["gitlab:gitlab.com"], want)
	}
}

func TestMain(m *testing.M) {
	// The tests run git as the service does, without the user's settings.
	os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	os.Exit(m.Run())
}
