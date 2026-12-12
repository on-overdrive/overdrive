package reviews

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Keys of the board settings. The board first read only Gitea, whose keys
// are still read when the new ones were never written.
const (
	boardEnabledKey             = "reviews.board.enabled"
	boardIntervalKey            = "reviews.board.intervalMinutes"
	boardNotificationsKey       = "reviews.board.notifications"
	legacyBoardEnabledKey       = "reviews.gitea.boardEnabled"
	legacyBoardIntervalKey      = "reviews.gitea.boardIntervalMinutes"
	legacyBoardNotificationsKey = "reviews.gitea.boardNotifications"
)

const (
	defaultBoardIntervalMinutes = 3
	maximumBoardIntervalMinutes = 120
)

// BoardSettings tell whether the pull request board is on and how it is
// checked in the background: every IntervalMinutes, or never when it is 0,
// with a notification for each change when Notify is on. A disabled board
// is neither read nor checked.
type BoardSettings struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"intervalMinutes"`
	Notify          bool `json:"notify"`
}

// boardWatcher keeps the latest board and the reading changes are told from.
type boardWatcher struct {
	// reading lets one reading of the board run at a time.
	reading sync.Mutex
	mutex   sync.Mutex
	latest  *PullRequestBoard
	// baseline is the latest reading without problems: a reading missing
	// pull requests because a search failed must not announce them again.
	baseline *PullRequestBoard
	// accounts and pulls spare requests from one reading to the next: the
	// login of each forge, keyed by provider and host, and the review state
	// of each Gitea pull request.
	accounts map[string]string
	pulls    boardCache
	// generation changes when the connection changes, so that a reading
	// under way does not bring back the cache of the previous connection.
	generation int
	// woken tells the watch loop that its settings or the connection changed.
	woken chan struct{}
}

func newBoardWatcher() *boardWatcher {
	return &boardWatcher{woken: make(chan struct{}, 1)}
}

func (watcher *boardWatcher) wake() {
	select {
	case watcher.woken <- struct{}{}:
	default:
	}
}

// forget drops the readings and the cache, when the connection changes.
func (watcher *boardWatcher) forget() {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	watcher.latest, watcher.baseline = nil, nil
	watcher.accounts, watcher.pulls = nil, nil
	watcher.generation++
}

func (watcher *boardWatcher) cached() (map[string]string, boardCache, int) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	return maps.Clone(watcher.accounts), watcher.pulls, watcher.generation
}

// keep stores the cache of a reading, unless the connection changed since
// the reading started.
func (watcher *boardWatcher) keep(generation int, accounts map[string]string, pulls boardCache) {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	if watcher.generation == generation {
		watcher.accounts, watcher.pulls = accounts, pulls
	}
}

// BoardSettings returns whether the board is on and how it is checked.
func (service *Service) BoardSettings() BoardSettings {
	watch := BoardSettings{IntervalMinutes: defaultBoardIntervalMinutes}
	watch.Enabled = service.boardSetting(boardEnabledKey, legacyBoardEnabledKey) != "false"
	if value := service.boardSetting(boardIntervalKey, legacyBoardIntervalKey); value != "" {
		if minutes, err := strconv.Atoi(value); err == nil {
			watch.IntervalMinutes = min(max(minutes, 0), maximumBoardIntervalMinutes)
		}
	}
	watch.Notify = service.boardSetting(boardNotificationsKey, legacyBoardNotificationsKey) != "false"
	return watch
}

// boardSetting reads a board setting, else the one the Gitea board wrote.
func (service *Service) boardSetting(key string, legacyKey string) string {
	if value, found, _ := service.store.settings.Get(key); found {
		return value
	}
	return service.store.setting(legacyKey)
}

// SetBoardSettings turns the board on or off and changes how it is checked.
func (service *Service) SetBoardSettings(watch BoardSettings) error {
	if err := service.store.settings.Set(boardEnabledKey, strconv.FormatBool(watch.Enabled)); err != nil {
		return err
	}
	if !watch.Enabled {
		service.watcher.forget()
	}
	minutes := min(max(watch.IntervalMinutes, 0), maximumBoardIntervalMinutes)
	if err := service.store.settings.Set(boardIntervalKey, strconv.Itoa(minutes)); err != nil {
		return err
	}
	if err := service.store.settings.Set(boardNotificationsKey, strconv.FormatBool(watch.Notify)); err != nil {
		return err
	}
	service.watcher.wake()
	return nil
}

// LatestBoard returns the board of the latest reading, or reads it when
// there is none yet.
func (service *Service) LatestBoard() (PullRequestBoard, error) {
	service.watcher.mutex.Lock()
	latest := service.watcher.latest
	service.watcher.mutex.Unlock()
	if latest != nil {
		return *latest, nil
	}
	return service.Board()
}

// WatchBoard reads the board of the service at once, then at the chosen
// interval, until the context ends. A failed reading waits for the next one;
// the board shows the failure when the user opens it. It is a function rather
// than a method so that the frontend cannot start it.
func WatchBoard(ctx context.Context, service *Service) {
	for {
		if settings := service.BoardSettings(); service.boardConnected() && settings.Enabled && settings.IntervalMinutes > 0 {
			_, _ = service.Board()
		}
		// Without an interval, only a change of the settings wakes the loop.
		var tick <-chan time.Time
		var timer *time.Timer
		if settings := service.BoardSettings(); settings.Enabled && settings.IntervalMinutes > 0 {
			minutes := settings.IntervalMinutes
			timer = time.NewTimer(time.Duration(minutes) * time.Minute)
			tick = timer.C
		}
		select {
		case <-ctx.Done():
		case <-service.watcher.woken:
		case <-tick:
		}
		if timer != nil {
			timer.Stop()
		}
		if ctx.Err() != nil {
			return
		}
	}
}

// recordBoard keeps a new reading, announces it and, when asked, publishes
// what changed since the previous reading without problems.
func (service *Service) recordBoard(board PullRequestBoard) {
	watcher := service.watcher
	watcher.mutex.Lock()
	watcher.latest = &board
	baseline := watcher.baseline
	clean := len(board.Problems) == 0
	if clean {
		watcher.baseline = &board
	}
	watcher.mutex.Unlock()

	if clean && baseline != nil && sameAccounts(baseline.Accounts, board.Accounts) && service.BoardSettings().Notify {
		for _, change := range boardChanges(*baseline, board) {
			service.publisher.Publish(domain.EventPullRequestChanged, change)
		}
	}
	service.publisher.Publish(domain.EventPullRequestBoardRead, domain.PullRequestBoardReadEvent{ReadAt: time.Now().Format(time.RFC3339)})
}

// sameAccounts tells that two readings come from the same logins: a
// reading of another account, or of a newly connected forge, announces
// nothing.
func sameAccounts(left []BoardAccount, right []BoardAccount) bool {
	return slices.Equal(left, right)
}

// boardConnected tells that a forge can be read: Gitea, or GitHub or GitLab
// with a token.
func (service *Service) boardConnected() bool {
	return service.giteaConnected() || len(service.gitHubBoardHosts()) > 0 || service.gitLabConnected()
}

// gitLabConnected tells that GitLab has a token, saved or lent by its CLI.
func (service *Service) gitLabConnected() bool {
	return service.store.gitLabToken() != ""
}

func (service *Service) giteaConnected() bool {
	return service.store.setting(giteaSiteKey) != "" && service.store.secret(giteaTokenName) != ""
}
