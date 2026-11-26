package terminals

import (
	"sync"
	"time"
)

// outputBatcher groups terminal output into chunks sent at most once per
// interval. An agent printing thousands of small writes would otherwise send
// thousands of events to the frontend.
type outputBatcher struct {
	// publishing keeps chunks published one at a time, in the order of the
	// output: the timer and a full queue may flush at the same moment.
	publishing sync.Mutex
	mutex      sync.Mutex
	interval   time.Duration
	maximum    int
	pending    []byte
	// pendingOffset is the offset of the first pending byte in the whole
	// output.
	pendingOffset int64
	timer         *time.Timer
	flush         func(chunk []byte, offset int64)
}

func newOutputBatcher(interval time.Duration, maximum int, flush func(chunk []byte, offset int64)) *outputBatcher {
	return &outputBatcher{interval: interval, maximum: maximum, flush: flush}
}

// Add queues a chunk found at the given offset of the whole output. It
// flushes immediately once the queue exceeds the maximum size, otherwise after
// the interval.
func (batcher *outputBatcher) Add(chunk []byte, offset int64) {
	batcher.mutex.Lock()
	if len(batcher.pending) == 0 {
		batcher.pendingOffset = offset
	}
	batcher.pending = append(batcher.pending, chunk...)
	if len(batcher.pending) >= batcher.maximum {
		batcher.mutex.Unlock()
		batcher.Flush()
		return
	}
	if batcher.timer == nil {
		batcher.timer = time.AfterFunc(batcher.interval, batcher.Flush)
	}
	batcher.mutex.Unlock()
}

// Flush sends the queued output now.
func (batcher *outputBatcher) Flush() {
	batcher.publishing.Lock()
	defer batcher.publishing.Unlock()
	batcher.mutex.Lock()
	ready, offset := batcher.takePendingLocked()
	batcher.mutex.Unlock()
	if len(ready) > 0 {
		batcher.flush(ready, offset)
	}
}

func (batcher *outputBatcher) takePendingLocked() ([]byte, int64) {
	if batcher.timer != nil {
		batcher.timer.Stop()
		batcher.timer = nil
	}
	ready := batcher.pending
	batcher.pending = nil
	return ready, batcher.pendingOffset
}
