package usage

import "time"

// TranscriptCounter counts the tokens of single transcripts, such as those of
// subagents, reading only what was added to them since the last count.
type TranscriptCounter struct {
	logs transcriptLogs
}

// NewTranscriptCounter returns a counter that has read nothing yet.
func NewTranscriptCounter() *TranscriptCounter {
	return &TranscriptCounter{}
}

// TokensOf adds up the tokens of a transcript, each answer once; none when it
// cannot be read.
func (counter *TranscriptCounter) TokensOf(file string) Tokens {
	reading := newTranscriptReading(time.Time{})
	counter.logs.addTo(reading, []string{file})
	return tokensSince(reading.answers, time.Time{})
}
