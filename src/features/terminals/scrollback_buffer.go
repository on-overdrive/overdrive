package terminals

import "sync"

// scrollbackBuffer keeps the most recent output of a terminal so the frontend
// can redraw it after switching tasks or reloading. Once full, the oldest
// bytes are dropped.
type scrollbackBuffer struct {
	mutex    sync.Mutex
	capacity int
	data     []byte
}

func newScrollbackBuffer(capacity int) *scrollbackBuffer {
	return &scrollbackBuffer{capacity: capacity, data: make([]byte, 0, capacity)}
}

// Write appends a chunk, dropping the oldest bytes beyond the capacity.
func (buffer *scrollbackBuffer) Write(chunk []byte) {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()

	if len(chunk) >= buffer.capacity {
		buffer.data = append(buffer.data[:0], chunk[len(chunk)-buffer.capacity:]...)
		return
	}

	overflow := len(buffer.data) + len(chunk) - buffer.capacity
	if overflow > 0 {
		buffer.data = append(buffer.data[:0], buffer.data[overflow:]...)
	}
	buffer.data = append(buffer.data, chunk...)
}

// Snapshot returns a copy of the kept output.
func (buffer *scrollbackBuffer) Snapshot() []byte {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	return append([]byte{}, buffer.data...)
}
