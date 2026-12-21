//go:build windows

package confinement

import "sync"

// workerCount is how many files are changed at once: more brings little, as
// the drive is shared with the rest of the computer.
const workerCount = 4

// workers do small tasks on files, several at once.
type workers struct {
	tasks chan func()
	group sync.WaitGroup
}

func startWorkers() *workers {
	started := &workers{tasks: make(chan func(), workerCount)}
	for range workerCount {
		started.group.Go(func() {
			for task := range started.tasks {
				task()
			}
		})
	}
	return started
}

func (started *workers) do(task func()) {
	started.tasks <- task
}

// wait returns once every task is done; none may follow.
func (started *workers) wait() {
	close(started.tasks)
	started.group.Wait()
}
