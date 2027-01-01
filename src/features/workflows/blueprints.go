package workflows

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// blueprintFormat is the version of the files older versions read too.
	blueprintFormat = 1
	// guardedBlueprintFormat is the one of the workflows whose stages have
	// checks, a conversation of their own or a limit: an older version refuses
	// it, where it would drop them silently.
	guardedBlueprintFormat = 2
	// basedBlueprintFormat is the one of those that bring in the latest base.
	basedBlueprintFormat = 3
	// testedBlueprintFormat is the one of those that give the user cases to test.
	testedBlueprintFormat = 4
	// maximumBlueprintSize is far above what a workflow takes.
	maximumBlueprintSize     = 1024 * 1024
	blueprintFilePermissions = 0o644
)

// blueprint is a workflow as a file to share: without what belongs to the
// computer it comes from, its identifier and its tasks.
type blueprint struct {
	// Format marks the file as a blueprint, and tells how to read it.
	Format int     `json:"overdriveWorkflow"`
	Name   string  `json:"name"`
	Icon   string  `json:"icon"`
	Stages []Stage `json:"stages"`
	Links  []Link  `json:"links"`
	Input  *Input  `json:"input,omitempty"`
}

// encodeBlueprint writes a workflow for people to read and compare too.
func encodeBlueprint(workflow Workflow) ([]byte, error) {
	var content bytes.Buffer
	encoder := json.NewEncoder(&content)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(blueprint{
		Format: workflow.blueprintFormat(), Name: workflow.Name, Icon: workflow.Icon, Stages: workflow.Stages, Links: workflow.Links, Input: workflow.Input,
	})
	if err != nil {
		return nil, fmt.Errorf("writing the blueprint: %w", err)
	}
	return content.Bytes(), nil
}

func (workflow Workflow) blueprintFormat() int {
	format := blueprintFormat
	for _, stage := range workflow.Stages {
		switch {
		case stage.TestCases:
			return testedBlueprintFormat
		case stage.LatestBase:
			format = basedBlueprintFormat
		case stage.Checks || stage.FreshSession || stage.MaximumRounds > 0:
			format = max(format, guardedBlueprintFormat)
		}
	}
	return format
}

// isBlueprint reports whether a JSON file says it is a blueprint, valid or not.
func isBlueprint(content []byte) bool {
	var marked struct {
		Format *json.RawMessage `json:"overdriveWorkflow"`
	}
	return json.Unmarshal(content, &marked) == nil && marked.Format != nil
}

// decodeBlueprint reads a workflow, not saved yet: it has no identifier.
func decodeBlueprint(content []byte) (Workflow, error) {
	if !isBlueprint(content) {
		return Workflow{}, invalid("this file is not a workflow exported from Overdrive")
	}
	var read blueprint
	if err := json.Unmarshal(content, &read); err != nil {
		return Workflow{}, failures.Wrap(failures.KindInvalidInput, "this workflow cannot be read: "+err.Error(), err)
	}
	if read.Format > testedBlueprintFormat {
		return Workflow{}, invalid("this workflow comes from a newer version of Overdrive: update to import it")
	}
	workflow := Workflow{Name: strings.TrimSpace(read.Name), Icon: read.Icon, Stages: read.Stages, Links: read.Links, Input: read.Input}
	if workflow.Links == nil {
		workflow.Links = []Link{}
	}
	return workflow, workflow.validate()
}

// readBlueprintFile returns the content of a file, unless it is too large to
// be a blueprint.
func readBlueprintFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening the blueprint: %w", err)
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, maximumBlueprintSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading the blueprint: %w", err)
	}
	if len(content) > maximumBlueprintSize {
		return nil, invalid("this file is too large to be a workflow")
	}
	return content, nil
}
