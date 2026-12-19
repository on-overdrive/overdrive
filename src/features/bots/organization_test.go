package bots

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

type fakeTranscripts map[string]string

func (transcripts fakeTranscripts) Transcript(_ string, sessionID string) string {
	return transcripts[sessionID]
}

func conversationsOf(t *testing.T, service *Service, botID string) map[string]Conversation {
	t.Helper()
	listed, err := service.Conversations(botID)
	if err != nil {
		t.Fatal(err)
	}
	byTerminal := map[string]Conversation{}
	for _, conversation := range listed {
		byTerminal[conversation.TerminalID] = conversation
	}
	return byTerminal
}

func TestConversationsArePinnedAndSortedIntoFolders(t *testing.T) {
	service, _, _, sessions := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	first, second := domain.AgentTerminalID(bot.TaskID)+"-a", domain.AgentTerminalID(bot.TaskID)+"-b"
	now := time.Now()
	sessions.sessions = []domain.AgentSession{
		{ID: "s2", TerminalID: second, StartedAt: now},
		{ID: "s1", TerminalID: first, StartedAt: now.Add(-time.Hour), EndedAt: &now},
	}

	folder, err := service.CreateFolder(bot.ID, "  Reports ")
	if err != nil || folder.Name != "Reports" {
		t.Fatalf("CreateFolder() = %+v, %v", folder, err)
	}
	if _, err := service.CreateFolder(bot.ID, "reports"); err == nil {
		t.Fatal("two folders took the same name")
	}
	if err := service.MoveConversation(bot.ID, first, folder.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.PinConversation(bot.ID, second, true); err != nil {
		t.Fatal(err)
	}
	conversations := conversationsOf(t, service, bot.ID)
	if conversations[first].FolderID != folder.ID || conversations[second].FolderID != "" || !conversations[second].Pinned || conversations[first].Pinned {
		t.Fatalf("conversations = %+v", conversations)
	}
	if !conversations[first].LastActivityAt.Equal(now) || !conversations[second].LastActivityAt.Equal(now) {
		t.Fatalf("last activity = %v, %v", conversations[first].LastActivityAt, conversations[second].LastActivityAt)
	}
	if err := service.MoveConversation(bot.ID, "terminal-of-another-bot", folder.ID); err == nil {
		t.Fatal("the conversation of another bot was moved")
	}

	service.PinConversation(bot.ID, second, false)
	service.RenameFolder(bot.ID, folder.ID, "Weekly")
	if folders, _ := service.Folders(bot.ID); len(folders) != 1 || folders[0].Name != "Weekly" {
		t.Fatalf("folders = %+v", folders)
	}
	// Deleting the folder sets its conversations free, and deletes none.
	if err := service.DeleteFolder(bot.ID, folder.ID); err != nil {
		t.Fatal(err)
	}
	conversations = conversationsOf(t, service, bot.ID)
	if len(conversations) != 2 || conversations[first].FolderID != "" || conversations[second].Pinned {
		t.Fatalf("conversations = %+v", conversations)
	}
	if err := service.DeleteFolder(bot.ID, folder.ID); err == nil {
		t.Fatal("a folder was deleted twice")
	}
}

func TestFoldersAreReorderedAndConversationsGoneLeaveNoGhost(t *testing.T) {
	service, _, _, sessions := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	terminal := domain.AgentTerminalID(bot.TaskID) + "-a"
	sessions.sessions = []domain.AgentSession{{ID: "s1", TerminalID: terminal, StartedAt: time.Now()}}
	one, _ := service.CreateFolder(bot.ID, "One")
	two, _ := service.CreateFolder(bot.ID, "Two")
	three, _ := service.CreateFolder(bot.ID, "Three")
	service.MoveFolder(bot.ID, three.ID, 0)
	service.MoveFolder(bot.ID, one.ID, 99)
	folders, _ := service.Folders(bot.ID)
	if got := []string{folders[0].ID, folders[1].ID, folders[2].ID}; !slices.Equal(got, []string{three.ID, two.ID, one.ID}) {
		t.Fatalf("folders = %+v", folders)
	}

	service.MoveConversation(bot.ID, terminal, one.ID)
	service.PinConversation(bot.ID, terminal, true)
	// The conversation disappears from disk.
	sessions.sessions = nil
	if conversations := conversationsOf(t, service, bot.ID); len(conversations) != 0 {
		t.Fatalf("conversations = %+v", conversations)
	}
	record := service.store.organization(bot.ID)
	if len(record.Pinned) != 0 || len(record.Folders[2].Conversations) != 0 {
		t.Fatalf("ghosts left: %+v", record)
	}
}

func TestTheLastActivityFollowsTheTranscript(t *testing.T) {
	service, _, _, sessions := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	terminal := domain.AgentTerminalID(bot.TaskID) + "-a"
	file := t.TempDir() + "/session.jsonl"
	if err := writeFile(file, "{}\n"); err != nil {
		t.Fatal(err)
	}
	written := time.Now().Add(-3 * time.Hour).Truncate(time.Second)
	if err := osChtimes(file, written); err != nil {
		t.Fatal(err)
	}
	UseTranscripts(service, fakeTranscripts{"provider-1": file})
	sessions.sessions = []domain.AgentSession{{ID: "s1", TerminalID: terminal, ProviderSessionIdentifier: "provider-1", StartedAt: time.Now().Add(-5 * time.Hour)}}
	if got := conversationsOf(t, service, bot.ID)[terminal].LastActivityAt; !got.Equal(written) {
		t.Fatalf("last activity = %v, want %v", got, written)
	}
}

func osChtimes(path string, moment time.Time) error {
	return os.Chtimes(path, moment, moment)
}

func TestSearchFindsTheConversationsByTitleAndMessages(t *testing.T) {
	service, _, _, sessions := newTestService(t)
	bot, _ := service.Create(Draft{Name: "Atlas", ProviderIdentifier: "claude-code"})
	directory := t.TempDir()
	write := func(name string, lines ...string) string {
		path := directory + "/" + name
		if err := writeFile(path, strings.Join(lines, "\n")+"\n"); err != nil {
			t.Fatal(err)
		}
		return path
	}
	backups := write("backups.jsonl",
		`{"type":"user","message":{"role":"user","content":"Please check the nightly BACKUPS of the database server, they failed twice last week and nobody noticed"}}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"The backup job ran at 2am"},{"type":"tool_use","name":"Bash","input":{"command":"secretcommand"}}]}}`)
	other := write("other.jsonl", `{"payload":{"content":"nothing about it, only the disks"}}`)
	broken := write("broken.jsonl", `not json at all`)

	terminal := func(suffix string) string { return domain.AgentTerminalID(bot.TaskID) + suffix }
	now := time.Now()
	sessions.sessions = []domain.AgentSession{
		{ID: "s1", TerminalID: terminal("-a"), ProviderSessionIdentifier: "p1", StartedAt: now.Add(-time.Hour)},
		{ID: "s2", TerminalID: terminal("-b"), ProviderSessionIdentifier: "p2", StartedAt: now},
		{ID: "s3", TerminalID: terminal("-c"), ProviderSessionIdentifier: "p3", StartedAt: now.Add(-2 * time.Hour)},
	}
	UseTranscripts(service, fakeTranscripts{"p1": backups, "p2": other, "p3": broken})
	service.RenameConversation(bot.ID, terminal("-b"), "Disk cleanup")

	matches, err := service.SearchConversations(bot.ID, "  backups  server ")
	if err != nil || len(matches) != 1 || matches[0].TerminalID != terminal("-a") || !matches[0].InMessages {
		t.Fatalf("matches = %+v, %v", matches, err)
	}
	if !strings.Contains(matches[0].Excerpt, "BACKUPS") || len(matches[0].Excerpt) > 200 || !strings.HasSuffix(matches[0].Excerpt, "…") {
		t.Fatalf("excerpt = %q", matches[0].Excerpt)
	}
	// A title is searched, and the words may be split between title and messages.
	byTitle, _ := service.SearchConversations(bot.ID, "cleanup")
	if len(byTitle) != 1 || byTitle[0].InMessages || byTitle[0].Excerpt != "Disk cleanup" {
		t.Fatalf("by title = %+v", byTitle)
	}
	mixed, _ := service.SearchConversations(bot.ID, "disk disks")
	if len(mixed) != 1 || !mixed[0].InMessages || mixed[0].TerminalID != terminal("-b") {
		t.Fatalf("mixed = %+v", mixed)
	}
	// What is not a message, such as the input of a tool, is not searched.
	if found, _ := service.SearchConversations(bot.ID, "secretcommand"); len(found) != 0 {
		t.Fatalf("found = %+v", found)
	}
	if found, err := service.SearchConversations(bot.ID, "   "); err != nil || len(found) != 0 {
		t.Fatalf("empty search = %+v, %v", found, err)
	}
}
