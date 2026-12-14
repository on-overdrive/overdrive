package ports

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

func TestParseNetstatKeepsTheListeningSockets(t *testing.T) {
	output := "\r\nConnexions actives\r\n\r\n" +
		"  Proto  Adresse locale         Adresse distante       État\r\n" +
		"  TCP    0.0.0.0:8080           0.0.0.0:0              LISTENING       4192\r\n" +
		"  TCP    [::1]:5432             [::]:0                 LISTENING       976\r\n" +
		"  TCP    127.0.0.1:51000        127.0.0.1:8080         ESTABLISHED     5000\r\n"

	got := parseNetstat(output)

	want := []Listener{
		{Port: 8080, Address: "0.0.0.0", ProcessID: 4192},
		{Port: 5432, Address: "[::1]", ProcessID: 976},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseNetstat() = %+v, want %+v", got, want)
	}
}

func TestParseTasklistNamesTheProcesses(t *testing.T) {
	output := "\"java.exe\",\"4192\",\"Console\",\"1\",\"812 000 Ko\"\r\n" +
		"\"node.exe\",\"976\",\"Console\",\"1\",\"90 000 Ko\"\r\n"

	got := parseTasklist(output)

	want := map[int]string{4192: "java.exe", 976: "node.exe"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseTasklist() = %v, want %v", got, want)
	}
}

func TestParseLsofReadsEachAddressOfEachProcess(t *testing.T) {
	output := "p312\ncnode\nf21\nn*:3000\nf22\nn[::1]:3001\np900\ncpostgres\nf5\nn127.0.0.1:5432\n"

	got := parseLsof(output)

	want := []Listener{
		{Port: 3000, Address: "*", ProcessID: 312, ProcessName: "node"},
		{Port: 3001, Address: "[::1]", ProcessID: 312, ProcessName: "node"},
		{Port: 5432, Address: "127.0.0.1", ProcessID: 900, ProcessName: "postgres"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseLsof() = %+v, want %+v", got, want)
	}
}

func TestListenersShowsEachPortOfAProcessOnceByPort(t *testing.T) {
	service := &Service{
		ownProcessID: 7,
		read: func(context.Context) ([]Listener, error) {
			return []Listener{
				{Port: 8080, Address: "0.0.0.0", ProcessID: 10},
				{Port: 4200, Address: "127.0.0.1", ProcessID: 7},
				{Port: 8080, Address: "[::]", ProcessID: 10},
			}, nil
		},
	}

	got, err := service.Listeners()
	if err != nil {
		t.Fatal(err)
	}

	want := []Listener{
		{Port: 4200, Address: "127.0.0.1", ProcessID: 7, Own: true},
		{Port: 8080, Address: "0.0.0.0", ProcessID: 10},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Listeners() = %+v, want %+v", got, want)
	}
}

func TestStopRefusesToStopOverdrive(t *testing.T) {
	stopped := false
	service := &Service{
		ownProcessID: 7,
		stop: func(context.Context, int) error {
			stopped = true
			return nil
		},
	}

	err := service.Stop(7)

	if !failures.Is(err, failures.KindInvalidInput) || stopped {
		t.Errorf("Stop(own) = %v, stopped = %v", err, stopped)
	}
}

func TestStopTellsWhyTheProcessDidNotStop(t *testing.T) {
	service := &Service{
		stop: func(context.Context, int) error { return errors.New("access denied") },
	}

	err := service.Stop(42)

	var failure *failures.Failure
	if !errors.As(err, &failure) || failure.Message != "could not stop process 42: access denied" {
		t.Errorf("Stop() = %v", err)
	}
}

func TestStopTellsWhenOnlyAnAdministratorCan(t *testing.T) {
	service := &Service{stop: func(context.Context, int) error { return errNeedsAdministrator }}
	if err := service.Stop(42); !failures.Is(err, failures.KindNeedsAdministrator) {
		t.Errorf("Stop() = %v, want a need for an administrator", err)
	}
}

func TestStopAsAdministratorOnlyStopsWhatMayStop(t *testing.T) {
	stopped := []int{}
	service := &Service{
		ownProcessID: 7,
		read: func(context.Context) ([]Listener, error) {
			return []Listener{
				{Port: 8080, ProcessID: 10, ProcessName: "java.exe"},
				{Port: 4200, ProcessID: 7, ProcessName: "overdrive.exe"},
				{Port: 49664, ProcessID: 900, ProcessName: "LSASS.exe"},
				{Port: 445, ProcessID: 4, ProcessName: "System"},
				{Port: 5000, ProcessID: 12},
			}, nil
		},
		stopElevated: func(processID int) error {
			stopped = append(stopped, processID)
			return nil
		},
	}
	for _, processID := range []int{7, 900, 4, 12, 999} {
		if err := service.StopAsAdministrator(processID); err == nil {
			t.Errorf("StopAsAdministrator(%d) was accepted", processID)
		}
	}
	if err := service.StopAsAdministrator(10); err != nil || !reflect.DeepEqual(stopped, []int{10}) {
		t.Errorf("StopAsAdministrator(10) = %v, stopped = %v", err, stopped)
	}
}
