package reviews

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// observedStates are the states of the pull request of a task, as told.
type observedStates []string

func (states *observedStates) ObservePullRequest(_ string, state string) {
	*states = append(*states, state)
}

// A server of builds out of reach hid that the pull request was merged, and
// its task waited for nothing.
func TestOnlyAPullRequestThatCannotBeReadIsNotTold(t *testing.T) {
	broken := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(broken.Close)
	merged := func() *fakeGitLab {
		return &fakeGitLab{summaries: []object{gitLabSummary("3", "Cart", "merged", false, 1)}}
	}
	for name, testCase := range map[string]struct {
		connect ConnectionRequest
		want    []string
	}{
		"Jenkins fails": {ConnectionRequest{Service: ProviderJenkins, SiteURL: broken.URL, User: "ada", Token: "secret"}, []string{PullRequestMerged}},
		"Sonar fails":   {ConnectionRequest{Service: ProviderSonar, SiteURL: broken.URL, Token: "secret"}, []string{PullRequestMerged}},
		"GitLab fails":  {ConnectionRequest{Service: ProviderGitLab, Token: "wrong"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			fake := merged()
			fake.sent = map[string]object{}
			forge := httptest.NewServer(fake)
			t.Cleanup(forge.Close)
			service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
			if err := service.Save(ConnectionRequest{Service: ProviderGitLab, SiteURL: forge.URL, Token: "secret"}); err != nil {
				t.Fatal(err)
			}
			if testCase.connect.Service == ProviderGitLab {
				testCase.connect.SiteURL = forge.URL
			}
			if err := service.Save(testCase.connect); err != nil {
				t.Fatal(err)
			}
			if err := service.SetJenkinsJob("project", "acme/api"); err != nil {
				t.Fatal(err)
			}
			if err := service.SetSonarProject("project", "acme_api"); err != nil {
				t.Fatal(err)
			}
			states := observedStates{}
			UsePullRequestObserver(service, &states)
			review, err := service.Review(ReviewRequest{
				TaskID: "task", ProjectID: "project", WorktreePath: newWorkspaceOf(t, forge.URL+"/acme/team/api.git"), Branch: "feature",
			})
			if err != nil || len(review.Problems) == 0 {
				t.Fatalf("review = %+v, %v, want the problem shown", review, err)
			}
			if !slices.Equal(states, testCase.want) {
				t.Fatalf("told = %q, want %q; problems = %q", states, testCase.want, review.Problems)
			}
		})
	}
}
