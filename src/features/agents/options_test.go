package agents

import (
	"reflect"
	"testing"
)

func TestSplitArgumentsKeepsQuotedText(t *testing.T) {
	arguments, err := SplitArguments(`--allowedTools "Bash(npm test)" --add-dir '../shared lib'  --verbose`)
	expected := []string{"--allowedTools", "Bash(npm test)", "--add-dir", "../shared lib", "--verbose"}
	if err != nil || !reflect.DeepEqual(arguments, expected) {
		t.Fatalf("SplitArguments() = %q, %v", arguments, err)
	}
	if _, err := SplitArguments(`--add-dir "open`); err == nil {
		t.Fatal("an open quote was accepted")
	}
}

func TestCatalogArgumentsCombineModeModelAndExtraFlags(t *testing.T) {
	catalog := Catalog{
		Modes:     []Mode{{Identifier: "default"}, {Identifier: "plan", Arguments: []string{"--permission-mode", "plan"}}},
		ModelFlag: "--model",
	}
	arguments, err := catalog.Arguments(Options{Mode: "plan", Model: " opus ", ExtraArguments: "--verbose"})
	expected := []string{"--permission-mode", "plan", "--model", "opus", "--verbose"}
	if err != nil || !reflect.DeepEqual(arguments, expected) {
		t.Fatalf("Arguments() = %q, %v", arguments, err)
	}
	if arguments, _ := catalog.Arguments(Options{}); len(arguments) != 0 {
		t.Fatalf("Arguments() of the defaults = %q", arguments)
	}
}
