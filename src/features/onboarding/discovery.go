package onboarding

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// maximumCandidates bounds the folders offered, the most recent first.
const maximumCandidates = 30

// worktreesMarker is in the git directory of a linked worktree:
// <repository>/.git/worktrees/<name>.
const worktreesMarker = string(filepath.Separator) + ".git" + string(filepath.Separator) + "worktrees" + string(filepath.Separator)

// Places is where folders cannot become projects: the home folder itself
// and the folders under Excluded, such as temporary folders and those of
// applications.
type Places struct {
	Home     string
	Excluded []string
}

// repositoryRootOf returns the git repository holding directory, the main
// checkout for a linked worktree, or the directory itself outside git.
func repositoryRootOf(directory string) (string, bool) {
	for current := directory; ; {
		marker := filepath.Join(current, ".git")
		if information, err := os.Stat(marker); err == nil {
			if information.IsDir() {
				return current, true
			}
			if main := mainCheckoutOf(marker); main != "" {
				return main, true
			}
			return current, true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return directory, false
		}
		current = parent
	}
}

// mainCheckoutOf reads the .git file of a linked worktree, which points to
// a folder of the git directory of the main checkout.
func mainCheckoutOf(gitFile string) string {
	content, err := os.ReadFile(gitFile)
	if err != nil {
		return ""
	}
	gitDirectory := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(content)), "gitdir:"))
	if !filepath.IsAbs(gitDirectory) {
		gitDirectory = filepath.Join(filepath.Dir(gitFile), gitDirectory)
	}
	index := strings.Index(filepath.Clean(gitDirectory), worktreesMarker)
	if index < 0 {
		return ""
	}
	return filepath.Clean(gitDirectory)[:index]
}

// excluded tells the folders never offered: gone, the home folder, under
// an excluded folder, or already a project.
func excluded(directory string, places Places, known map[string]bool) bool {
	if known[directory] || directory == places.Home {
		return true
	}
	for _, excluded := range places.Excluded {
		if excluded != "" && (directory == excluded || strings.HasPrefix(directory, excluded+string(filepath.Separator))) {
			return true
		}
	}
	information, err := os.Stat(directory)
	return err != nil || !information.IsDir()
}

// resumableAt tells whether a session can resume from root: Claude Code
// finds a session only from the folder it ran in, Codex and OpenCode by
// its identifier.
func resumableAt(session FoundSession, root string) bool {
	return session.ProviderIdentifier != ClaudeCode || session.Directory == root
}

// groupByRepository gathers the sessions by the repository they ran in, the
// folders most recently worked in first.
func groupByRepository(sessions []FoundSession, places Places, known map[string]bool) ([]Candidate, map[string][]FoundSession) {
	byRoot := map[string][]FoundSession{}
	gitRoots := map[string]bool{}
	roots := map[string]string{}
	for _, session := range sessions {
		directory := filepath.Clean(session.Directory)
		root, found := roots[directory]
		if !found {
			var git bool
			root, git = repositoryRootOf(directory)
			roots[directory] = root
			gitRoots[root] = gitRoots[root] || git
		}
		session.Directory = directory
		byRoot[root] = append(byRoot[root], session)
	}

	candidates := []Candidate{}
	for root, found := range byRoot {
		if excluded(root, places, known) {
			delete(byRoot, root)
			continue
		}
		candidates = append(candidates, candidateOf(root, gitRoots[root], found))
	}
	sort.Slice(candidates, func(first, second int) bool {
		return candidates[first].LastActiveAt > candidates[second].LastActiveAt
	})
	if len(candidates) > maximumCandidates {
		candidates = candidates[:maximumCandidates]
	}
	return candidates, byRoot
}

func candidateOf(root string, git bool, sessions []FoundSession) Candidate {
	candidate := Candidate{Path: root, Name: filepath.Base(root), GitRepository: git, Sessions: len(sessions)}
	uses := map[string]int{}
	var last time.Time
	for _, session := range sessions {
		uses[session.ProviderIdentifier]++
		if resumableAt(session, root) {
			candidate.Resumable++
		}
		if session.UpdatedAt.After(last) {
			last = session.UpdatedAt
		}
	}
	for provider := range uses {
		candidate.Agents = append(candidate.Agents, provider)
	}
	sort.Slice(candidate.Agents, func(first, second int) bool {
		if uses[candidate.Agents[first]] != uses[candidate.Agents[second]] {
			return uses[candidate.Agents[first]] > uses[candidate.Agents[second]]
		}
		return candidate.Agents[first] < candidate.Agents[second]
	})
	candidate.LastActiveAt = last.UnixMilli()
	return candidate
}
