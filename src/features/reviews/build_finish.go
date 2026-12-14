package reviews

import (
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
)

// buildFinishWatch remembers the last state of the builds of each task, to
// tell when one that was running ends.
type buildFinishWatch struct {
	mutex sync.Mutex
	// states holds the last state of each build, by task, branch and build.
	states map[string]string
}

func newBuildFinishWatch() *buildFinishWatch {
	return &buildFinishWatch{states: map[string]string{}}
}

// observe records the builds just read for the branch of a task and returns
// those seen running before that now have a result, and the quality gates
// that went from passing to failing or back.
func (watch *buildFinishWatch) observe(taskID string, branch string, builds []Build) []domain.BuildFinishedEvent {
	watch.mutex.Lock()
	defer watch.mutex.Unlock()
	finished := []domain.BuildFinishedEvent{}
	for _, build := range builds {
		key := taskID + "\n" + branch + "\n" + build.Provider + "\n" + build.Name
		previous, known := watch.states[key]
		watch.states[key] = build.Status
		if known && (inProgress(previous) && hasResult(build.Status) || gateTurned(build.Provider, previous, build.Status)) {
			finished = append(finished, domain.BuildFinishedEvent{
				TaskID:   taskID,
				Branch:   branch,
				Provider: build.Provider,
				Name:     build.Name,
				Status:   build.Status,
				URL:      build.URL,
			})
		}
	}
	return finished
}

// gateTurned tells that a quality gate, which is never seen running, has a
// new result.
func gateTurned(provider string, previous string, current string) bool {
	return provider == ProviderSonar && previous != current && hasResult(previous) && hasResult(current)
}

func inProgress(status string) bool {
	return status == BuildRunning || status == BuildPending
}

func hasResult(status string) bool {
	switch status {
	case BuildPassing, BuildFailing, BuildUnstable, BuildAborted:
		return true
	default:
		return false
	}
}
