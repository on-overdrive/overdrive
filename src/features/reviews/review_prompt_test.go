package reviews

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

func TestReviewPromptKeepsWhatTheUserWrote(t *testing.T) {
	cases := []struct {
		name  string
		saved ReviewPrompt
		want  ReviewPrompt
	}{
		{"both texts", ReviewPrompt{Brief: "Review #{number}", FirstInstruction: "Go"}, ReviewPrompt{Brief: "Review #{number}", FirstInstruction: "Go"}},
		{"blank texts restore the default", ReviewPrompt{Brief: "  \n", FirstInstruction: " "}, ReviewPrompt{}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service := newTestService(newMemoryStore(), newMemoryStore(), projects{}, eventbus.New())
			if err := service.SetReviewPrompt(testCase.saved); err != nil {
				t.Fatal(err)
			}
			if got := service.ReviewPrompt(); got != testCase.want {
				t.Fatalf("review prompt = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
