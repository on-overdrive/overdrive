package diffs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// pollInterval is how often a watched worktree is checked. Polling git is
// cheaper and more reliable than watching every directory of a large tree,
// and only the worktrees on screen are watched.
const pollInterval = 1500 * time.Millisecond

// ChangeWatcher announces when the files of a watched worktree change.
type ChangeWatcher struct {
	publisher eventbus.Publisher

	mutex    sync.Mutex
	watching map[string]context.CancelFunc
}

// NewChangeWatcher returns a watcher publishing diff changes on the bus.
func NewChangeWatcher(publisher eventbus.Publisher) *ChangeWatcher {
	return &ChangeWatcher{publisher: publisher, watching: map[string]context.CancelFunc{}}
}

// Watch starts watching the worktree of a task, replacing an earlier watch.
func (watcher *ChangeWatcher) Watch(taskID string, worktreePath string) {
	watcher.Unwatch(taskID)
	ctx, cancel := context.WithCancel(context.Background())

	watcher.mutex.Lock()
	watcher.watching[taskID] = cancel
	watcher.mutex.Unlock()

	go watcher.poll(ctx, taskID, worktreePath)
}

// Unwatch stops watching the worktree of a task.
func (watcher *ChangeWatcher) Unwatch(taskID string) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	if cancel, exists := watcher.watching[taskID]; exists {
		cancel()
		delete(watcher.watching, taskID)
	}
}

// Stop ends every watch.
func (watcher *ChangeWatcher) Stop() {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	for taskID, cancel := range watcher.watching {
		cancel()
		delete(watcher.watching, taskID)
	}
}

func (watcher *ChangeWatcher) poll(ctx context.Context, taskID string, worktreePath string) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	previous := fingerprint(ctx, worktreePath)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			current := fingerprint(ctx, worktreePath)
			if current != previous {
				previous = current
				watcher.publisher.Publish(domain.EventDiffChanged, domain.DiffChangedEvent{TaskID: taskID})
			}
		}
	}
}

// fingerprint summarises the state of a worktree: HEAD, the status of every
// changed file, and the size and time of those files, so that editing an
// already modified file is noticed too.
func fingerprint(ctx context.Context, worktreePath string) string {
	runner := gitcommand.NewRunner(worktreePath)
	head, _ := runner.Run(ctx, "rev-parse", "HEAD")
	status, _ := runner.Run(ctx, "-c", "core.quotePath=false", "status", "--porcelain=v1", "-z", "--untracked-files=all")

	hash := sha256.New()
	hash.Write([]byte(head))
	hash.Write([]byte(status))
	for _, entry := range strings.Split(status, "\x00") {
		if len(entry) < 4 {
			continue
		}
		if information, err := os.Stat(filepath.Join(worktreePath, entry[3:])); err == nil {
			fmt.Fprintf(hash, "%s:%d:%d;", entry[3:], information.Size(), information.ModTime().UnixNano())
		}
	}
	return hex.EncodeToString(hash.Sum(nil))
}
