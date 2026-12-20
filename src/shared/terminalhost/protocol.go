package terminalhost

// protocolVersion changes when a host and an application can no longer
// understand each other. Adding an optional field does not change it.
const protocolVersion = 1

// Kinds of the messages, one JSON object each.
const (
	// From the application.
	kindHello      = "hello"
	kindSpawn      = "spawn"
	kindWrite      = "write"
	kindResize     = "resize"
	kindClose      = "close"
	kindForeground = "foreground"
	kindDetach     = "detach"
	// From the host.
	kindWelcome = "welcome"
	kindReply   = "reply"
	kindOutput  = "output"
	kindExit    = "exit"
)

// message is everything the application and the host tell each other; each
// kind uses the fields it needs.
type message struct {
	Kind    string `json:"kind"`
	Version int    `json:"version,omitempty"`
	// Request pairs a reply with the message it answers.
	Request uint64 `json:"request,omitempty"`
	// Process identifies a process; the application chooses it, so it knows
	// where output goes before the first byte arrives.
	Process       uint64         `json:"process,omitempty"`
	Specification *Specification `json:"specification,omitempty"`
	Data          []byte         `json:"data,omitempty"`
	Columns       int            `json:"columns,omitempty"`
	Rows          int            `json:"rows,omitempty"`
	Arguments     []string       `json:"arguments,omitempty"`
	ExitCode      int            `json:"exitCode,omitempty"`
	Error         string         `json:"error,omitempty"`
	// Confines, in the welcome, tells a host that confines processes: an
	// older one would ignore the confinement and leave them free.
	Confines bool `json:"confines,omitempty"`
	// Processes, in the welcome, are those a previous application left.
	Processes []keptProcess `json:"processes,omitempty"`
}

// keptProcess is a process found by the application that reattaches.
type keptProcess struct {
	Process  uint64 `json:"process"`
	Label    []byte `json:"label,omitempty"`
	History  []byte `json:"history,omitempty"`
	Exited   bool   `json:"exited,omitempty"`
	ExitCode int    `json:"exitCode,omitempty"`
}
