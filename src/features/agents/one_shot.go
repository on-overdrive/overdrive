package agents

// OneShot is a command that answers one question and exits. It may read the
// files of its working directory but changes nothing.
type OneShot struct {
	// Arguments start with the executable; the question is given on its
	// standard input.
	Arguments []string
}

// OneShotProvider is a provider able to answer a question without a
// terminal; model is empty for the default one.
type OneShotProvider interface {
	OneShot(model string) OneShot
}
