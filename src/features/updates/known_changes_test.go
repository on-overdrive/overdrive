package updates

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// taggedChangelogs is the changelog of each release tag.
type taggedChangelogs map[string]string

func (changelogs taggedChangelogs) Changelog(_ context.Context, tag string) (string, error) {
	if content, found := changelogs[tag]; found {
		return content, nil
	}
	return "", errors.New("not found")
}

func TestAnUpdateLeavesOutWhatADevelopmentVersionListed(t *testing.T) {
	const released = "## [0.29.0] - 2026-12-19\n### Added\n- Accounts.\n"
	changelogs := taggedChangelogs{
		"v0.31.0-dev": "## [Unreleased]\n### Added\n- The sandbox of\n  an agent.\n" + released,
		// The same change, wrapped otherwise, then one more.
		"v0.32.0-dev": "## [Unreleased]\n### Added\n- The sandbox of an agent.\n- The badge.\n" + released,
		"v0.32.1-dev": "## [Unreleased]\n### Added\n- The sandbox of an agent.\n- The badge.\n" + released,
		"v0.33.0":     "## [Unreleased]\n## [0.33.0] - 2026-12-21\n### Added\n- The sandbox of an agent.\n- The badge.\n### Fixed\n- The order.\n" + released,
	}
	for _, test := range []struct {
		name, current, latest string
		want                  []string
	}{
		{"from one development version to the next", "0.31.0-dev", "0.32.0-dev", []string{"The badge."}},
		{"to the stable version", "0.31.0-dev", "0.33.0", []string{"The badge.", "The order."}},
		{"with nothing new", "0.32.0-dev", "0.32.1-dev", nil},
		{"from a stable version", "0.29.0", "0.32.0-dev", []string{"The sandbox of an agent.", "The badge."}},
		{"from a version without a changelog", "0.30.0-dev", "0.32.0-dev", []string{"The sandbox of an agent.", "The badge."}},
	} {
		t.Run(test.name, func(t *testing.T) {
			found := &updater.Release{Version: test.latest, Notes: "## Added\n- Everything again."}
			var got []string
			for _, version := range describeRelease(context.Background(), found, test.current, changelogs).Changes {
				for _, section := range version.Sections {
					got = append(got, section.Items...)
				}
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("changes = %q, want %q", got, test.want)
			}
		})
	}
}
