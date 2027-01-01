package workflows

import (
	"encoding/json"
	"fmt"
)

// InputSource tells what the tasks of a workflow are made from.
type InputSource string

// Input sources.
const (
	// InputManual is what the user writes.
	InputManual InputSource = "manual"
	// InputJira is an issue of Jira.
	InputJira InputSource = "jira"
	// InputLinear is an issue of Linear.
	InputLinear InputSource = "linear"
)

// Input is the block of the graph the tasks of a workflow come from.
type Input struct {
	Source InputSource `json:"source"`
	X      int         `json:"x"`
	Y      int         `json:"y"`
}

func (source InputSource) valid() bool {
	switch source {
	case InputManual, InputJira, InputLinear:
		return true
	default:
		return false
	}
}

// encodeInput writes an input to store; one the user never changed is empty.
func encodeInput(input *Input) (string, error) {
	if input == nil {
		return "", nil
	}
	content, err := json.Marshal(input)
	if err != nil {
		return "", fmt.Errorf("writing the input: %w", err)
	}
	return string(content), nil
}

func decodeInput(content string) (*Input, error) {
	if content == "" {
		return nil, nil //nolint:nilnil // A workflow may have no input of its own.
	}
	var input Input
	if err := json.Unmarshal([]byte(content), &input); err != nil {
		return nil, fmt.Errorf("reading the input: %w", err)
	}
	return &input, nil
}
