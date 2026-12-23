package workflows

import "testing"

func TestTheAgentsReadTheNamesOfTheStagesMentioned(t *testing.T) {
	workflow := Workflow{Stages: []Stage{{Name: "Review"}, {Name: "Review code"}, {Name: "Vérification"}}}
	for text, want := range map[string]string{
		"Send it to @Review code, else to @review.": "Send it to “Review code”, else to “Review”.",
		"(@Vérification)":                           "(“Vérification”)",
		"@Review @Review":                           "“Review” “Review”",
		"@Reviewers, me@review and @src/main.go":    "@Reviewers, me@review and @src/main.go",
	} {
		if got := workflow.withStageNames(text); got != want {
			t.Errorf("read %q, want %q", got, want)
		}
	}
}
