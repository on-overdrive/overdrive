package updates

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

type fakeVersions struct {
	versions []PublishedVersion
}

func (source fakeVersions) Versions(context.Context) ([]PublishedVersion, error) {
	return source.versions, nil
}

func TestVersionsLeaveOutTheRunningOneAndTheOtherChannel(t *testing.T) {
	settings := memorySettings{}
	service := NewService(settings)
	Use(service, &fakeController{version: "1.3.0"}, nil)
	UseVersions(service, fakeVersions{versions: []PublishedVersion{
		{Version: "1.4.0-dev", Prerelease: true},
		{Version: "1.3.0"},
		{Version: "1.2.0"},
	}})

	read := func() []string {
		versions, err := service.Versions()
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, version := range versions {
			names = append(names, version.Version)
		}
		return names
	}
	if got := read(); !slices.Equal(got, []string{"1.2.0"}) {
		t.Errorf("stable channel: %v; want [1.2.0]", got)
	}
	settings[channelSettingKey] = string(ChannelDevelopment)
	if got := read(); !slices.Equal(got, []string{"1.4.0-dev", "1.2.0"}) {
		t.Errorf("dev channel: %v; want [1.4.0-dev 1.2.0]", got)
	}
}

// choosingController offers the release of the version the service chose,
// as the provider does.
type choosingController struct {
	fakeController
	service *Service
	chosen  string
}

func (controller *choosingController) Check(ctx context.Context) (*updater.Release, error) {
	controller.chosen = ChosenVersionOf(controller.service)
	if controller.chosen != "" && controller.chosen != "0.8.0" {
		controller.release = nil
	}
	return controller.fakeController.Check(ctx)
}

func TestCheckVersionOffersAnOlderVersion(t *testing.T) {
	controller := &choosingController{fakeController: fakeController{
		version: "0.9.0",
		release: &updater.Release{Version: "0.8.0", Notes: "## Fixed\n- A crash."},
	}}
	service := installableService(controller, &fakeChangelog{content: sampleChangelog})
	controller.service = service

	status, err := service.CheckVersion("v0.8.0")
	if err != nil {
		t.Fatal(err)
	}
	if controller.chosen != "0.8.0" {
		t.Errorf("the check looked for %q; want 0.8.0", controller.chosen)
	}
	if ChosenVersionOf(service) != "" {
		t.Error("the chosen version outlived its check")
	}
	if status.Release == nil || !status.Release.Older || status.Release.Version != "0.8.0" {
		t.Fatalf("release = %+v; want the older 0.8.0", status.Release)
	}
	if len(status.Release.Changes) != 1 || status.Release.Changes[0].Version != "0.8.0" {
		t.Errorf("changes = %+v; want the notes of 0.8.0", status.Release.Changes)
	}

	if _, err := service.CheckVersion("0.7.0"); !errors.Is(err, ErrVersionNotPublished) {
		t.Errorf("unpublished version: %v; want ErrVersionNotPublished", err)
	}
	if _, err := service.CheckVersion("latest"); err == nil {
		t.Error("a word was taken for a version")
	}
}

func TestReleaseChoiceTransportAnswersWithTheChosenVersion(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		chosen string
		status int
	}{
		{"1.2.0", http.StatusOK},
		{"1.4.0-dev", http.StatusOK},
		{"1.5.0", http.StatusNotFound},
		{"1.9.0", http.StatusNotFound},
	} {
		var requested []string
		server := releasesServer(t, now, &requested)
		client := &http.Client{Transport: releaseChoiceTransport{
			base:          http.DefaultTransport,
			minimumAge:    func() time.Duration { return 7 * 24 * time.Hour },
			channel:       func() Channel { return ChannelStable },
			chosenVersion: func() string { return test.chosen },
			now:           func() time.Time { return now },
		}}
		response, err := client.Get(server.URL + "/repos/acme/app/releases/latest")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if response.StatusCode != test.status ||
			(test.status == http.StatusOK && !strings.Contains(string(body), `"tag_name":"v`+test.chosen+`"`)) {
			t.Errorf("%s: status %d, body %s; want %d", test.chosen, response.StatusCode, body, test.status)
		}
	}
}

func TestGitHubProviderListsThePublishedVersions(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	var requested []string
	server := releasesServer(t, now, &requested)
	provider := &GitHubProvider{repository: "acme/app", client: server.Client(), baseURL: server.URL}

	versions, err := provider.Versions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, version := range versions {
		names = append(names, version.Version)
	}
	want := []string{"1.5.0-dev", "1.4.0", "1.4.0-dev", "1.3.0", "1.2.0"}
	if !slices.Equal(names, want) {
		t.Errorf("versions = %v; want %v", names, want)
	}
	if !versions[0].Prerelease || versions[1].Prerelease {
		t.Errorf("prereleases = %+v", versions[:2])
	}
}
