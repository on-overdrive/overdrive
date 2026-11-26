package terminals

import "sync"

// scrollbackBuffer keeps the most recent output of a terminal so the frontend
// can redraw it after switching tasks or reloading. Once full, the oldest
// bytes are dropped.
type scrollbackBuffer struct {
	mutex    sync.Mutex
	capacity int
	data     []byte
	// total counts every byte ever written, so a chunk can be placed in the
	// whole output by its offset.
	total int64
}

func newScrollbackBuffer(capacity int) *scrollbackBuffer {
	return &scrollbackBuffer{capacity: capacity, data: make([]byte, 0, capacity)}
}

// Write appends a chunk, dropping the oldest bytes beyond the capacity, and
// returns the offset of the chunk in the whole output.
func (buffer *scrollbackBuffer) Write(chunk []byte) int64 {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()

	offset := buffer.total
	buffer.total += int64(len(chunk))

	if len(chunk) >= buffer.capacity {
		buffer.data = append(buffer.data[:0], chunk[len(chunk)-buffer.capacity:]...)
		return offset
	}

	overflow := len(buffer.data) + len(chunk) - buffer.capacity
	if overflow > 0 {
		buffer.data = append(buffer.data[:0], buffer.data[overflow:]...)
	}
	buffer.data = append(buffer.data, chunk...)
	return offset
}

// Snapshot returns a copy of the kept output and the offset of its end in the
// whole output.
func (buffer *scrollbackBuffer) Snapshot() ([]byte, int64) {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	return append([]byte{}, buffer.data...), buffer.total
}
