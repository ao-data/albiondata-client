package doubleclick

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestHandler(t *testing.T) {
	const ms = time.Millisecond
	tests := []struct {
		name string
		gaps []time.Duration // time between consecutive clicks
		want int
	}{
		{"single click", nil, 0},
		{"fast double-click", []time.Duration{150 * ms}, 1},
		{"slow double-click", []time.Duration{500 * ms}, 1},
		{"two separate clicks", []time.Duration{2000 * ms}, 0},
		{"triple click opens once", []time.Duration{150 * ms, 150 * ms}, 1},
		{"single click then double-click", []time.Duration{2000 * ms, 150 * ms}, 1},
		{"two double-clicks", []time.Duration{150 * ms, 2000 * ms, 150 * ms}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				got := 0
				click := Handler(func() { got++ })
				click()
				for _, gap := range tt.gaps {
					time.Sleep(gap)
					click()
				}
				if got != tt.want {
					t.Errorf("fn called %d times, want %d", got, tt.want)
				}
			})
		})
	}
}
