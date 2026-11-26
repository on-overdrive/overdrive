//go:build !darwin || purego

package windowchrome

import "unsafe"

func measure(unsafe.Pointer) Metrics {
	return Metrics{}
}
