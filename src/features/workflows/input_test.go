package workflows

import (
	"reflect"
	"testing"
)

func TestAWorkflowKeepsItsInput(t *testing.T) {
	service, _ := newTestService(t)
	for name, input := range map[string]*Input{
		"none":   nil,
		"manual": {Source: InputManual, X: 30, Y: -140},
		"jira":   {Source: InputJira},
	} {
		t.Run(name, func(t *testing.T) {
			workflow := sample()
			workflow.Input = input
			saved, err := service.Save(workflow)
			if err != nil {
				t.Fatal(err)
			}
			found, err := service.repository.Find(saved.ID)
			if err != nil || !reflect.DeepEqual(found.Input, input) {
				t.Fatalf("Find() = %+v, %v, want the input %+v", found.Input, err, input)
			}
		})
	}
}

func TestSaveRefusesAnUnknownInput(t *testing.T) {
	service, _ := newTestService(t)
	workflow := sample()
	workflow.Input = &Input{Source: "email"}
	if _, err := service.Save(workflow); err == nil {
		t.Fatal("Save() accepted an unknown source")
	}
}
