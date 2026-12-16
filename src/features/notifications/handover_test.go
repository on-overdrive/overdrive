package notifications

import "testing"

func TestAReportNobodyReceivesIsReplayedByTheNextListener(t *testing.T) {
	directory := t.TempDir() + "/spool"
	first, err := NewHookListener(nil)
	if err != nil {
		t.Fatal(err)
	}
	first.SetSpoolDirectory(directory)
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	identity := first.Identity()
	for name, value := range first.Environment("task", "agent") {
		t.Setenv(name, value)
	}
	first.Stop()
	for _, event := range []string{hookEventPromptSubmitted, HookEventStatusLine, hookEventTurnCompleted} {
		if _, err := SendHookReport(event, nil); err == nil {
			t.Fatal("a report reached a stopped listener")
		}
	}

	sink := &recordingSink{}
	next, err := NewHookListener(sink)
	if err != nil {
		t.Fatal(err)
	}
	next.SetSpoolDirectory(directory)
	next.TakeOver(identity)
	if err := next.Start(); err != nil {
		t.Fatal(err)
	}
	defer next.Stop()
	next.ReplaySpool()
	next.ReplaySpool()

	if next.Identity() != identity {
		t.Fatalf("Identity() = %+v, want %+v", next.Identity(), identity)
	}
	if len(sink.statuses) != 2 || sink.statuses[0] != "running" || sink.statuses[1] != "completed" {
		t.Fatalf("statuses %v, want each replayed once, in order", sink.statuses)
	}
}
