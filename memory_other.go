//go:build !windows

package main

import "runtime/debug"

func trimBackgroundMemory() {
	debug.FreeOSMemory()
}
