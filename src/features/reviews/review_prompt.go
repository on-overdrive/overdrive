package reviews

import "strings"

// Keys of the review prompt the user wrote in place of the default one.
const (
	reviewBriefKey       = "reviews.reviewPrompt.brief"
	reviewInstructionKey = "reviews.reviewPrompt.firstInstruction"
)

// ReviewPrompt is what an agent reviewing a pull request is told, as the
// user wrote it; an empty field keeps the default text of the interface.
type ReviewPrompt struct {
	// Brief is the template of the context of the review task, with
	// placeholders such as {number} or {baseBranch}.
	Brief string `json:"brief"`
	// FirstInstruction is what the agent is told when it starts at once.
	FirstInstruction string `json:"firstInstruction"`
}

// ReviewPrompt returns the review prompt the user wrote.
func (service *Service) ReviewPrompt() ReviewPrompt {
	return ReviewPrompt{
		Brief:            service.store.setting(reviewBriefKey),
		FirstInstruction: service.store.setting(reviewInstructionKey),
	}
}

// SetReviewPrompt saves the review prompt; blank fields restore the default.
func (service *Service) SetReviewPrompt(prompt ReviewPrompt) error {
	if err := service.store.settings.Set(reviewBriefKey, blankToEmpty(prompt.Brief)); err != nil {
		return err
	}
	return service.store.settings.Set(reviewInstructionKey, blankToEmpty(prompt.FirstInstruction))
}

func blankToEmpty(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return text
}
