package stayawake

// Power is what the system does with the computer.
type Power interface {
	// KeepAwake keeps the computer from sleeping until the returned function
	// is called; the screen may still turn off.
	KeepAwake() (release func(), err error)
	TurnScreenOff() error
	LockScreen() error
	Sleep() error
	// Supported tells whether the system can keep the computer awake.
	Supported() bool
}

// Agents counts the agents at work.
type Agents interface {
	Working() int
}

// Settings stores the options chosen last.
type Settings interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}
