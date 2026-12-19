package updates

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// releasesServer lists, from newest to oldest, a draft, prereleases published
// three and ten days before now and releases published two days, four days and
// two weeks before now.
func releasesServer(t *testing.T, now time.Time, requested *[]string) *httptest.Server {
	t.Helper()
	day := 24 * time.Hour
	at := func(age time.Duration) string { return now.Add(-age).Format(time.RFC3339) }
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		*requested = append(*requested, request.URL.RequestURI())
		if request.URL.Path == "/repos/acme/app/releases/latest" {
			_, _ = io.WriteString(writer, `{"tag_name":"v1.4.0"}`)
			return
		}
		_, _ = io.WriteString(writer, `[
			{"tag_name":"v1.5.0","draft":true},
			{"tag_name":"v1.4.0","published_at":"`+at(2*day)+`"},
			{"tag_name":"v1.5.0-dev","prerelease":true,"published_at":"`+at(3*day)+`"},
			{"tag_name":"v1.3.0","published_at":"`+at(4*day)+`"},
			{"tag_name":"v1.4.0-dev","prerelease":true,"published_at":"`+at(10*day)+`"},
			{"tag_name":"v1.2.0","published_at":"`+at(14*day)+`"}
		]`)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestReleaseChoiceTransportOffersTheNewestReleaseOfTheChannelOldEnough(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		channel Channel
		days    int
		status  int
		tag     string
	}{
		{ChannelStable, 0, http.StatusOK, "v1.4.0"},
		{ChannelStable, 1, http.StatusOK, "v1.4.0"},
		{ChannelStable, 3, http.StatusOK, "v1.3.0"},
		{ChannelStable, 7, http.StatusOK, "v1.2.0"},
		{ChannelStable, 30, http.StatusNotFound, ""},
		{ChannelDevelopment, 0, http.StatusOK, "v1.5.0-dev"},
		{ChannelDevelopment, 3, http.StatusOK, "v1.5.0-dev"},
		{ChannelDevelopment, 7, http.StatusOK, "v1.4.0-dev"},
		{ChannelDevelopment, 30, http.StatusNotFound, ""},
	} {
		var requested []string
		server := releasesServer(t, now, &requested)
		client := &http.Client{Transport: releaseChoiceTransport{
			base:       http.DefaultTransport,
			minimumAge: func() time.Duration { return time.Duration(test.days) * 24 * time.Hour },
			channel:    func() Channel { return test.channel },
			now:        func() time.Time { return now },
		}}
		response, err := client.Get(server.URL + "/repos/acme/app/releases/latest")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if response.StatusCode != test.status || (test.tag != "" && !strings.Contains(string(body), `"tag_name":"`+test.tag+`"`)) {
			t.Errorf("%s, %d days: status %d, body %s; want %d with %s", test.channel, test.days, response.StatusCode, body, test.status, test.tag)
		}
		want := "/repos/acme/app/releases?per_page=100"
		if test.channel == ChannelStable && test.days == 0 {
			want = "/repos/acme/app/releases/latest"
		}
		if len(requested) != 1 || requested[0] != want {
			t.Errorf("%s, %d days: requested %v; want %s", test.channel, test.days, requested, want)
		}
	}
}
