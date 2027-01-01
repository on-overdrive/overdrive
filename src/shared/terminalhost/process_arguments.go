package terminalhost

// ProcessArguments returns the command line of a process, nil when it ended
// or where the system does not tell.
func ProcessArguments(processID int) []string { return processArguments(processID) }
