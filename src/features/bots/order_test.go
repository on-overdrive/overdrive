package bots

import (
	"slices"
	"testing"
)

func names(t *testing.T, service *Service) []string {
	t.Helper()
	bots, err := service.List()
	if err != nil {
		t.Fatal(err)
	}
	listed := []string{}
	for _, bot := range bots {
		listed = append(listed, bot.Name)
	}
	return listed
}

func newBots(t *testing.T, service *Service, botNames ...string) map[string]Bot {
	t.Helper()
	created := map[string]Bot{}
	for _, name := range botNames {
		bot, err := service.Create(Draft{Name: name, ProviderIdentifier: "claude-code"})
		if err != nil {
			t.Fatal(err)
		}
		created[name] = bot
	}
	return created
}

func TestNewBotsGoAtTheEndAndTheUserOrdersThem(t *testing.T) {
	service, _, _, _ := newTestService(t)
	created := newBots(t, service, "A", "B", "C", "D")
	if got := names(t, service); !slices.Equal(got, []string{"A", "B", "C", "D"}) {
		t.Fatalf("order = %v", got)
	}
	if err := service.Move(created["D"].ID, 0); err != nil {
		t.Fatal(err)
	}
	if got := names(t, service); !slices.Equal(got, []string{"D", "A", "B", "C"}) {
		t.Fatalf("after Move = %v", got)
	}
	if err := service.MoveBefore(created["A"].ID, created["C"].ID); err != nil {
		t.Fatal(err)
	}
	if got := names(t, service); !slices.Equal(got, []string{"D", "B", "A", "C"}) {
		t.Fatalf("after MoveBefore = %v", got)
	}
	if err := service.MoveBefore(created["D"].ID, ""); err != nil {
		t.Fatal(err)
	}
	if got := names(t, service); !slices.Equal(got, []string{"B", "A", "C", "D"}) {
		t.Fatalf("after moving to the end = %v", got)
	}
	if err := service.Move("missing", 0); err == nil {
		t.Fatal("a bot that does not exist was moved")
	}
	// A bot made afterwards goes last.
	newBots(t, service, "E")
	if got := names(t, service); got[4] != "E" {
		t.Fatalf("order = %v", got)
	}
}

func TestPinnedBotsShowFirstInTheirOwnOrder(t *testing.T) {
	service, _, _, _ := newTestService(t)
	created := newBots(t, service, "A", "B", "C", "D")
	service.SetPinned(created["C"].ID, true)
	service.SetPinned(created["B"].ID, true)
	listed, _ := service.List()
	if got := names(t, service); !slices.Equal(got, []string{"C", "B", "A", "D"}) || !listed[0].Pinned || listed[2].Pinned {
		t.Fatalf("order = %v", got)
	}
	// A pinned bot stays among the pinned ones, an unpinned bot among the rest.
	service.Move(created["B"].ID, 3)
	if got := names(t, service); !slices.Equal(got, []string{"C", "B", "A", "D"}) {
		t.Fatalf("a pinned bot left the pinned ones: %v", got)
	}
	service.Move(created["B"].ID, 0)
	service.Move(created["D"].ID, 0)
	if got := names(t, service); !slices.Equal(got, []string{"B", "C", "D", "A"}) {
		t.Fatalf("order = %v", got)
	}
	service.SetPinned(created["C"].ID, false)
	if got := names(t, service); !slices.Equal(got, []string{"B", "C", "D", "A"}) {
		t.Fatalf("an unpinned bot goes to the top of the others: %v", got)
	}
	if listed, _ := service.List(); listed[1].Pinned {
		t.Fatal("the bot is still pinned")
	}
}
