package contexts

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestParseProfileFile(t *testing.T) {
	frontmatter, instructions, err := parseProfileFile("---\nname: Review\nfiles: [docs/a.md]\n---\nRead carefully.\n")
	if err != nil {
		t.Fatal(err)
	}
	if frontmatter.Name != "Review" || len(frontmatter.Files) != 1 || instructions != "Read carefully." {
		t.Fatalf("parseProfileFile() = %+v, %q", frontmatter, instructions)
	}
}

func TestProfileRepositoryListsBuiltInAndSavedProfiles(t *testing.T) {
	repository := NewProfileRepository(t.TempDir())

	saved, err := repository.Save(domain.ContextProfile{Name: "Frontend", Instructions: "Use signals."})
	if err != nil {
		t.Fatal(err)
	}
	profiles, _ := repository.List()

	var builtIn, user int
	for _, profile := range profiles {
		switch profile.Source {
		case domain.ContextProfileSourceBuiltIn:
			builtIn++
		case domain.ContextProfileSourceUser:
			user++
			if profile.Identifier != saved.Identifier || profile.Instructions != "Use signals." {
				t.Fatalf("user profile = %+v", profile)
			}
		}
	}
	if builtIn < 3 || user != 1 {
		t.Fatalf("found %d built-in and %d user profiles", builtIn, user)
	}

	if err := repository.Delete("focused-change"); err == nil {
		t.Fatal("deleting a built-in profile must fail")
	}
}

func TestRenderCombinesProfileAndTaskContext(t *testing.T) {
	profile := domain.ContextProfile{Instructions: "Be brief.", Files: []string{"docs/architecture.md"}}
	rendered := Render(RenderRequest{
		TaskTitle: "Fix login", Branch: "fix-login", BaseBranch: "main", Profile: &profile,
		TaskContext: domain.TaskContext{IssueDescription: "Login fails on Safari.", PinnedFiles: []string{"src/login.ts", "docs/architecture.md"}},
	})

	for _, expected := range []string{"# Task: Fix login", "## Instructions\n\nBe brief.", "## Issue\n\nLogin fails on Safari.", "- `src/login.ts`"} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("rendered context misses %q:\n%s", expected, rendered)
		}
	}
	if strings.Count(rendered, "docs/architecture.md") != 1 {
		t.Fatalf("pinned files are not deduplicated:\n%s", rendered)
	}
}

func TestRenderIsEmptyWithoutContext(t *testing.T) {
	if rendered := Render(RenderRequest{TaskTitle: "Nothing"}); rendered != "" {
		t.Fatalf("Render() = %q, want empty", rendered)
	}
}

func TestRenderTellsHowToLinkATaskInAnotherProject(t *testing.T) {
	rendered := Render(RenderRequest{TaskTitle: "Rate limit", Branch: "feature/rate-limit", BaseBranch: "main", OtherProjects: []string{"library"}})
	for _, expected := range []string{"## Other projects", "`library`", `"$OVERDRIVE_CLI" task create --project`, "same branch, `feature/rate-limit`", "worktreePath"} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("rendered context misses %q:\n%s", expected, rendered)
		}
	}
}

func TestRenderGivesNoSharedBranchFromTheProjectFolder(t *testing.T) {
	rendered := Render(RenderRequest{TaskTitle: "main", Branch: "main", BaseBranch: "main", OtherProjects: []string{"web"}, MainWorkspace: true})
	if !strings.Contains(rendered, "on a new branch") || strings.Contains(rendered, "same branch, `main`") {
		t.Fatalf("context of a project folder:\n%s", rendered)
	}
}

func TestRenderBriefsTheLeadAndTheMembersOfATeam(t *testing.T) {
	request := RenderRequest{TaskTitle: "Orders", Branch: "orders", BaseBranch: "main", OtherProjects: []string{"web"}}
	if rendered := Render(request); !strings.Contains(rendered, "## Leading the tasks you start") || strings.Contains(rendered, "## Your team") {
		t.Fatalf("context of a lead:\n%s", rendered)
	}
	request.Lead = "Ticket (project api)"
	rendered := Render(request)
	for _, expected := range []string{"## Your team", "`Ticket (project api)`", "team signal", "team wait"} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("context of a member misses %q:\n%s", expected, rendered)
		}
	}
	if strings.Contains(rendered, "## Leading the tasks you start") {
		t.Fatalf("a member is told to lead:\n%s", rendered)
	}
}

func TestRenderTellsHowToRunTheApplication(t *testing.T) {
	request := RenderRequest{TaskTitle: "Login", Branch: "login", BaseBranch: "main", RunsApplication: true}
	rendered := Render(request)
	for _, expected := range []string{"## Running the application", `"$OVERDRIVE_CLI" app run`, `"$OVERDRIVE_CLI" app logs`} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("rendered context misses %q:\n%s", expected, rendered)
		}
	}
	request.RunsApplication = false
	if rendered := Render(request); rendered != "" {
		t.Fatalf("rendered %q", rendered)
	}
}

func TestRenderNamesTheSSHConnections(t *testing.T) {
	rendered := Render(RenderRequest{TaskTitle: "Logs", Branch: "logs", BaseBranch: "main", SSHConnections: []string{"prod", "staging"}})
	for _, expected := range []string{"## SSH connections", "`prod`, `staging`", "`overdrive` MCP server", `"$OVERDRIVE_CLI" ssh help`} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("rendered context misses %q:\n%s", expected, rendered)
		}
	}
}
