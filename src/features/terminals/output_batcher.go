package terminals

import (
	"sync"
	"time"
)

// outputBatcher groups terminal output into chunks sent at most once per
// interval. An agent printing thousands of small writes would otherwise send
// thousands of events to the frontend.
type outputBatcher struct {
	mutex    sync.Mutex
	interval time.Duration
	maximum  int
	pending  []byte
	timer    *time.Timer
	flush    func(chunk []byte)
}

func newOutputBatcher(interval time.Duration, maximum int, flush func(chunk []byte)) *outputBatcher {
	return &outputBatcher{interval: interval, maximum: maximum, flush: flush}
}

// Add queues a chunk. It flushes immediately once the queue exceeds the
// maximum size, otherwise after the interval.
func (batcher *outputBatcher) Add(chunk []byte) {
	batcher.mutex.Lock()
	batcher.pending = append(batcher.pending, chunk...)
	if len(batcher.pending) >= batcher.maximum {
		ready := batcher.takePendingLocked()
		batcher.mutex.Unlock()
		batcher.flush(ready)
		return
	}
	if batcher.timer == nil {
		batcher.timer = time.AfterFunc(batcher.interval, batcher.Flush)
	}
	batcher.mutex.Unlock()
}

// Flush sends the queued output now.
func (batcher *outputBatcher) Flush() {
	batcher.mutex.Lock()
	ready := batcher.takePendingLocked()
	batcher.mutex.Unlock()
	if len(ready) > 0 {
		batcher.flush(ready)
	}
}

func (batcher *outputBatcher) takePendingLocked() []byte {
	if batcher.timer != nil {
		batcher.timer.Stop()
		batcher.timer = nil
	}
	ready := batcher.pending
	batcher.pending = nil
	return ready
}
