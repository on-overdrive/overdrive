package files

import (
	"bufio"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	maximumLines = 1000
	maximumFiles = 200
	searchLimit  = 30 * time.Second
	// matchContext is how many characters of a long line are kept around its match.
	matchContext = 200
)

// Query is what to look for in the files of a workspace.
type Query struct {
	Text              string `json:"text"`
	CaseSensitive     bool   `json:"caseSensitive"`
	RegularExpression bool   `json:"regularExpression"`
}

// SearchResult holds the matching files, cut when there are too many matches.
type SearchResult struct {
	Files     []FileMatches `json:"files"`
	Truncated bool          `json:"truncated"`
}

// FileMatches are the matching lines of a file, its path relative to the
// workspace with forward slashes.
type FileMatches struct {
	Path  string      `json:"path"`
	Lines []LineMatch `json:"lines"`
}

// LineMatch is a matching line, numbered from 1; Start and End are the
// character offsets of the first match in Text.
type LineMatch struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
	Start  int    `json:"start"`
	End    int    `json:"end"`
}

// Search finds the lines matching the query in the files of a task's workspace:
// those git knows, ignored ones left out, or every text file outside git.
func (service *Service) Search(ctx context.Context, taskID string, query Query) (SearchResult, error) {
	folder, err := service.worktree(taskID)
	if err != nil {
		return SearchResult{}, err
	}
	pattern, err := compileQuery(query)
	if err != nil {
		return SearchResult{}, err
	}
	collector := &collector{pattern: pattern, result: SearchResult{Files: []FileMatches{}}}
	ctx, cancel := context.WithTimeout(ctx, searchLimit)
	defer cancel()
	runner := gitcommand.NewRunner(folder)
	var searchErr error
	if _, err := runner.Run(ctx, "rev-parse", "--is-inside-work-tree"); err == nil {
		searchErr = searchGit(ctx, runner, folder, collector)
	} else {
		searchErr = searchFolder(ctx, folder, collector)
	}
	// A search that ran out of time returns what it found so far.
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		collector.result.Truncated = true
		return collector.result, nil
	}
	return collector.result, searchErr
}

func compileQuery(query Query) (*regexp.Regexp, error) {
	expression := query.Text
	if !query.RegularExpression {
		expression = regexp.QuoteMeta(expression)
	}
	if !query.CaseSensitive {
		expression = "(?i)" + expression
	}
	pattern, err := regexp.Compile(expression)
	if err != nil {
		return nil, failures.Wrap(failures.KindInvalidInput, "invalid expression", err)
	}
	return pattern, nil
}

// searchGit lets git pick the files, so ignored ones are left out, and matches
// them like the other folders, with one regular expression dialect.
func searchGit(ctx context.Context, runner *gitcommand.Runner, folder string, collector *collector) error {
	output, err := runner.Run(ctx, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return failures.Wrap(failures.KindGitFailed, "could not list the files", err)
	}
	paths := strings.Split(output, "\x00")
	sort.Strings(paths)
	for _, path := range paths {
		if collector.result.Truncated || ctx.Err() != nil {
			break
		}
		if path != "" {
			scanFile(ctx, filepath.Join(folder, filepath.FromSlash(path)), path, collector)
		}
	}
	return nil
}

func searchFolder(ctx context.Context, folder string, collector *collector) error {
	return filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if collector.result.Truncated || ctx.Err() != nil {
			return filepath.SkipAll
		}
		relative, err := filepath.Rel(folder, path)
		if err == nil {
			scanFile(ctx, path, filepath.ToSlash(relative), collector)
		}
		return nil
	})
}

func scanFile(ctx context.Context, path string, relative string, collector *collector) {
	information, err := os.Lstat(path)
	if err != nil || !information.Mode().IsRegular() || information.Size() > maximumFileSize {
		return
	}
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = file.Close() }()
	probe := make([]byte, binaryProbeSize)
	read, _ := file.Read(probe)
	if isBinary(probe[:read]) {
		return
	}
	if _, err := file.Seek(0, 0); err != nil {
		return
	}
	reader := bufio.NewReader(file)
	for number := 1; ctx.Err() == nil; number++ {
		line, err := reader.ReadString('\n')
		if line != "" && !collector.add(relative, number, strings.TrimSuffix(line, "\n")) {
			return
		}
		if err != nil {
			return
		}
	}
}

// collector gathers the matching lines up to the caps.
type collector struct {
	pattern *regexp.Regexp
	result  SearchResult
	lines   int
}

// add records a line when it matches and tells whether to go on.
func (collector *collector) add(path string, number int, text string) bool {
	text = strings.TrimSuffix(text, "\r")
	bounds := collector.pattern.FindStringIndex(text)
	if bounds == nil {
		return true
	}
	files := collector.result.Files
	if len(files) == 0 || files[len(files)-1].Path != path {
		if len(files) == maximumFiles || collector.lines == maximumLines {
			collector.result.Truncated = true
			return false
		}
		files = append(files, FileMatches{Path: path})
	}
	if collector.lines == maximumLines {
		collector.result.Truncated = true
		return false
	}
	current := &files[len(files)-1]
	runes := []rune(text)
	start := len([]rune(text[:bounds[0]]))
	end := start + len([]rune(text[bounds[0]:bounds[1]]))
	windowStart := max(0, start-matchContext)
	windowEnd := min(len(runes), end+matchContext)
	shown := string(runes[windowStart:windowEnd])
	current.Lines = append(current.Lines, LineMatch{Number: number, Text: shown, Start: start - windowStart, End: end - windowStart})
	collector.result.Files = files
	collector.lines++
	return true
}
