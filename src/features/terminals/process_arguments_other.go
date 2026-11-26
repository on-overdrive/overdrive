//go:build !darwin && !linux && !windows

package terminals

func processArguments(int) []string {
	return nil
}
