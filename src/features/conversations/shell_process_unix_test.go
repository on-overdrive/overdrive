//go:build !windows

package conversations

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestPrintingGroups(t *testing.T) {
	cases := []struct {
		name   string
		output string
		groups []int
		others bool
	}{
		{"nothing", "", nil, false},
		{"a shell and its child", "p10\ng10\nf1\nf2\np11\ng10\nf1\nf2\n", []int{10}, false},
		{"an agent that holds the file", "p5\ng5\nf23\n", nil, true},
		{"a shell beside a reader", "p5\ng5\nf3\np10\ng10\nf1\n", []int{10}, true},
		{"no group", "p10\nf1\n", nil, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			groups, others := printingGroups(testCase.output)
			if !slices.Equal(groups, testCase.groups) || others != testCase.others {
				t.Fatalf("printingGroups() = %v, %v", groups, others)
			}
		})
	}
}

func TestBackgroundShellIsInspectedAndStopped(t *testing.T) {
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skip("lsof is not installed")
	}
	path := filepath.Join(t.TempDir(), "b1.output")
	output, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	// As Claude Code starts one: in its own group, printing to the file.
	command := exec.Command("/bin/sh", "-c", "echo ready; sleep 60; echo after")
	command.Stdout, command.Stderr = output, output
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- command.Wait() }()
	t.Cleanup(func() { _ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL) })
	// This process keeps the file open too, as a reader would: it must live.
	defer output.Close()

	service := NewService(nil, nil, nil, nil, nil)
	tracking := newShellTracking("task", domain.AgentSession{}, "")
	tracking.shells = []trackedShell{{BackgroundShell: domain.BackgroundShell{ID: "b1", Command: "Serve"}, script: "serve", outputPath: path}}
	service.shells["terminal"] = tracking
	service.publishShells("task", "terminal", tracking.running())

	var details BackgroundShellDetails
	for deadline := time.Now().Add(5 * time.Second); details.Output == "" && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if details, err = service.InspectBackgroundShell("terminal", "b1"); err != nil {
			t.Fatal(err)
		}
	}
	if details.Output != "ready" || details.Script != "serve" {
		t.Fatalf("details = %+v", details)
	}

	if err := service.StopBackgroundShell("terminal", "b1"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the shell still runs")
	}
	if content, _ := os.ReadFile(path); strings.Contains(string(content), "after") {
		t.Fatalf("output = %q", content)
	}
	if events := service.BackgroundShells(); len(events) != 0 {
		t.Fatalf("events = %+v", events)
	}
	if _, err := service.InspectBackgroundShell("terminal", "b1"); err == nil {
		t.Fatal("a stopped shell is still inspected")
	}
}
