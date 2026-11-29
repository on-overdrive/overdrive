//go:build !darwin && !linux && !windows

package terminalhost

func processArguments(int) []string {
	return nil
}
