//go:build faultinject

package main

import (
	"os"
	"sync/atomic"
)

var lostApplied atomic.Bool

// Private marker files are available only in the explicit test build.
func ignorePong() bool { _, e := os.Stat("/var/lib/lighting/test-ignore-pong"); return e == nil }
func discardApplied() bool {
	if _, e := os.Stat("/var/lib/lighting/test-drop-applied"); e != nil {
		return false
	}
	return lostApplied.CompareAndSwap(false, true)
}
