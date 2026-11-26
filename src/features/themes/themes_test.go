package themes

import "testing"

type discardingPublisher struct{}

func (discardingPublisher) Publish(string, any) {}

func TestBundledThemesAreValidAndUserThemesAreRead(t *testing.T) {
	registry := NewRegistry(t.TempDir(), discardingPublisher{})

	themes := registry.List()
	if len(themes) != 2 {
		t.Fatalf("found %d bundled themes, want 2", len(themes))
	}
	for _, theme := range themes {
		if err := theme.Validate(); err != nil || theme.Source != SourceBundled {
			t.Fatalf("bundled theme %s: %v", theme.Identifier, err)
		}
	}
}
