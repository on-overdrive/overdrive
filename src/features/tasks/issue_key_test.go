package tasks

import "testing"

func TestIssueKeyOf(t *testing.T) {
	cases := []struct{ title, branch, want string }{
		{"ABC-123 Fix the login", "", "ABC-123"},
		{"[WEB-7] Fix the login", "feature/other", "WEB-7"},
		{"Fix the login", "feature/WEB-42-fix-login", "WEB-42"},
		{"Fix the login", "WEB-42", "WEB-42"},
		{"Fix ABC-1 later", "feature/fix-login", ""},
		{"Review", "release/2026-12", ""},
	}
	for _, testCase := range cases {
		if got := issueKeyOf(testCase.title, testCase.branch); got != testCase.want {
			t.Errorf("issueKeyOf(%q, %q) = %q, want %q", testCase.title, testCase.branch, got, testCase.want)
		}
	}
}
