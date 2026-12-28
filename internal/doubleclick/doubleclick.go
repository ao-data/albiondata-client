// Package doubleclick detects double-clicks from single-click callbacks.
package doubleclick

import (
	"sync"
	"time"
)

// interval is how close together two clicks must be. macOS and Windows both
// default to 500ms; the extra allows for delays in delivering the clicks.
const interval = 600 * time.Millisecond

// Handler returns a click callback that calls fn on every second click made
// within interval of the one before, and otherwise does nothing.
func Handler(fn func()) func() {
	var mu sync.Mutex
	var last time.Time
	return func() {
		mu.Lock()
		now := time.Now()
		double := !last.IsZero() && now.Sub(last) <= interval
		if double {
			last = time.Time{}
		} else {
			last = now
		}
		mu.Unlock()

		if double {
			fn()
		}
	}
}
