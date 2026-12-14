package files

import (
	"bufio"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	maximumLines = 1000
	maximumFiles = 200
	searchLimit  = 30 * time.Second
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
func (service *Service) Search(taskID string, query Query) (SearchResult, error) {
	folder, err := service.worktree(taskID)
	if err != nil {
		return SearchResult{}, err
	}
	pattern, err := compileQuery(query)
	if err != nil {
		return SearchResult{}, err
	}
	collector := &collector{pattern: pattern, result: SearchResult{Files: []FileMatches{}}}
	ctx, cancel := context.WithTimeout(context.Background(), searchLimit)
	defer cancel()
	runner := gitcommand.NewRunner(folder)
	if _, err := runner.Run(ctx, "rev-parse", "--is-inside-work-tree"); err == nil {
		err = searchGit(ctx, runner, query, collector)
	} else {
		err = searchFolder(folder, collector)
	}
	return collector.result, err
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

func searchGit(ctx context.Context, runner *gitcommand.Runner, query Query, collector *collector) error {
	arguments := []string{"-c", "core.quotePath=false", "grep", "-n", "-I", "--no-color", "--untracked"}
	if !query.CaseSensitive {
		arguments = append(arguments, "-i")
	}
	if query.RegularExpression {
		arguments = append(arguments, "-E")
	} else {
		arguments = append(arguments, "-F")
	}
	output, err := runner.Run(ctx, append(arguments, "-e", query.Text)...)
	var commandError *gitcommand.CommandError
	if errors.As(err, &commandError) {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil
		}
		return failures.Wrap(failures.KindGitFailed, "could not search the files", err)
	}
	for _, line := range strings.Split(output, "\n") {
		path, rest, _ := strings.Cut(line, ":")
		number, text, _ := strings.Cut(rest, ":")
		lineNumber, numberErr := strconv.Atoi(number)
		if numberErr == nil && !collector.add(path, lineNumber, text) {
			break
		}
	}
	return nil
}

func searchFolder(folder string, collector *collector) error {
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
		if collector.result.Truncated {
			return filepath.SkipAll
		}
		relative, err := filepath.Rel(folder, path)
		if err == nil {
			scanFile(path, filepath.ToSlash(relative), collector)
		}
		return nil
	})
}

func scanFile(path string, relative string, collector *collector) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	probe := make([]byte, binaryProbeSize)
	read, _ := file.Read(probe)
	if isBinary(probe[:read]) {
		return
	}
	if _, err := file.Seek(0, 0); err != nil {
		return
	}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for number := 1; scanner.Scan(); number++ {
		if !collector.add(relative, number, scanner.Text()) {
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
	start := len([]rune(text[:bounds[0]]))
	end := start + len([]rune(text[bounds[0]:bounds[1]]))
	current.Lines = append(current.Lines, LineMatch{Number: number, Text: text, Start: start, End: end})
	collector.result.Files = files
	collector.lines++
	return true
}
