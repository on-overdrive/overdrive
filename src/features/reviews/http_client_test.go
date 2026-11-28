package reviews

import (
	"context"
	"errors"
	"net/url"
	"testing"
)

func TestUnreachableReason(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{err: &url.Error{Op: "Get", URL: "https://jenkins.acme.com/me", Err: errors.New("no such host")}, want: "no such host"},
		{err: &url.Error{Op: "Get", URL: "https://jenkins.acme.com/me", Err: context.DeadlineExceeded}, want: "no answer within 15s"},
		{err: errors.New("broken"), want: "broken"},
		{
			err:  &url.Error{Op: "Get", URL: "https://sso.acme.com/login?state=secret", Err: errors.New("stopped after 10 redirects")},
			want: "stopped after 10 redirects, the last one to https://sso.acme.com/login",
		},
	}
	for _, testCase := range cases {
		if got := unreachableReason(testCase.err); got != testCase.want {
			t.Errorf("unreachableReason(%v) = %q; want %q", testCase.err, got, testCase.want)
		}
	}
}
