package bots

import (
	"os"
	"strings"
	"testing"
)

// editSoul changes the soul.md of a bot as the user does, in an editor.
func editSoul(t *testing.T, service *Service, botID string, edit func(string) string) {
	t.Helper()
	path, err := service.SoulFile(botID)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(edit(string(content))), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAnotherTemperamentLeavesTheRestOfTheSoul(t *testing.T) {
	service, _, _, _ := newTestService(t)
	draft := Draft{Name: "Atlas", ProviderIdentifier: "claude-code", Avatar: Avatar{Temperament: "grumpy"}}
	bot, err := service.Create(draft)
	if err != nil {
		t.Fatal(err)
	}
	editSoul(t, service, bot.ID, func(soul string) string {
		return "# Atlas\n\nWatches the servers.\n\n" + strings.Replace(soul, "flaky tests", "Mondays", 1) + "\nNever wakes me up at night.\n"
	})

	// The same temperament keeps the words the user gave it.
	draft.Name = "Atlas the second"
	if _, err := service.Update(bot.ID, draft); err != nil {
		t.Fatal(err)
	}
	if soul, _ := service.Soul(bot.ID); !strings.Contains(soul, "Mondays") {
		t.Fatalf("the user's words were lost:\n%s", soul)
	}

	draft.Avatar.Temperament = "dreamy"
	if _, err := service.Update(bot.ID, draft); err != nil {
		t.Fatal(err)
	}
	soul, _ := service.Soul(bot.ID)
	for _, expected := range []string{"# Atlas\n\nWatches the servers.", "You are dreamy.", "Never wakes me up at night."} {
		if !strings.Contains(soul, expected) {
			t.Fatalf("the soul misses %q:\n%s", expected, soul)
		}
	}
	if strings.Contains(soul, "grumpy") || strings.Contains(soul, "Mondays") {
		t.Fatalf("the previous temperament stayed:\n%s", soul)
	}
}

func TestASoulWrittenBeforeTemperamentsGetsOne(t *testing.T) {
	service, _, _, _ := newTestService(t)
	draft := Draft{Name: "Atlas", ProviderIdentifier: "claude-code"}
	bot, _ := service.Create(draft)
	editSoul(t, service, bot.ID, func(string) string { return "Calm and thorough." })
	draft.Avatar.Temperament = "smug"
	if _, err := service.Update(bot.ID, draft); err != nil {
		t.Fatal(err)
	}
	if soul, _ := service.Soul(bot.ID); !strings.HasPrefix(soul, "Calm and thorough.\n\nYou are smug.") {
		t.Fatalf("soul = %q", soul)
	}
}

func TestTheOtherBotsDoNotReadATemperamentAsTheirs(t *testing.T) {
	alone := withTemperament("", "shy")
	instructions := renderInstructions(Bot{Name: "Atlas"}, "", []peer{{name: "Pixel", soul: alone}})
	if strings.Contains(instructions, "You are shy") {
		t.Fatal("Atlas would take the temperament of Pixel for its own")
	}
	instructions = renderInstructions(Bot{Name: "Atlas"}, "", []peer{{name: "Pixel", soul: alone + "\nA designer with taste."}})
	if !strings.Contains(instructions, "**Pixel**: A designer with taste.") {
		t.Fatalf("Pixel is not introduced:\n%s", instructions)
	}
	if soul := withTemperament(alone, "unknown"); strings.TrimSpace(soul) != "" {
		t.Fatalf("soul = %q", soul)
	}
}
