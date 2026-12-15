package reviews

import (
	"encoding/json"
	"testing"
)

func TestReadsWhenAPullRequestWasMerged(t *testing.T) {
	const mergedAt = "2026-12-14T09:30:00Z"
	tests := []struct {
		name    string
		payload string
		read    func([]byte) (PullRequest, error)
		want    string
	}{
		{
			name:    "GitHub merged",
			payload: `{"state":"closed","merged_at":"` + mergedAt + `"}`,
			read:    decodeInto[gitHubPullRequest],
			want:    mergedAt,
		},
		{
			name:    "GitHub open",
			payload: `{"state":"open","merged_at":null}`,
			read:    decodeInto[gitHubPullRequest],
		},
		{
			name:    "Gitea merged",
			payload: `{"state":"closed","merged":true,"merged_at":"` + mergedAt + `"}`,
			read:    decodeInto[giteaPullRequest],
			want:    mergedAt,
		},
		{
			name:    "Gitea closed without merging",
			payload: `{"state":"closed","merged":false,"merged_at":null}`,
			read:    decodeInto[giteaPullRequest],
		},
		{
			name:    "GitLab merged",
			payload: `{"iid":"4","state":"merged","mergedAt":"` + mergedAt + `"}`,
			read:    decodeInto[gitLabMergeRequest],
			want:    mergedAt,
		},
		{
			name:    "GitLab open",
			payload: `{"iid":"4","state":"opened","mergedAt":null}`,
			read:    decodeInto[gitLabMergeRequest],
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pull, err := test.read([]byte(test.payload))
			if err != nil {
				t.Fatal(err)
			}
			if pull.MergedAt != test.want {
				t.Fatalf("merged at %q, want %q", pull.MergedAt, test.want)
			}
		})
	}
}

// decodeInto reads the pull request of a forge from its JSON.
func decodeInto[Forge interface{ toPullRequest() PullRequest }](payload []byte) (PullRequest, error) {
	var pull Forge
	err := json.Unmarshal(payload, &pull)
	return pull.toPullRequest(), err
}
