//go:build !darwin || !purego

package windowchrome

// letMouseThroughFileDrop has nothing to do here: Wails does it itself.
func letMouseThroughFileDrop() {}
