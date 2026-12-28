// Package locations maps Albion Online location IDs to display names.
package locations

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"
)

// locations.txt holds one "id: name" per line, generated from ao-bin-dumps
// by scripts/update-locations.sh.
//
//go:embed locations.txt
var raw string

var names = sync.OnceValue(func() map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		if id, name, ok := strings.Cut(line, ":"); ok {
			m[id] = strings.TrimSpace(name)
		}
	}
	return m
})

// Describe returns "Name (id)" for a known location ID, e.g.
// "Bridgewatch (2000)", or the ID unchanged if it has no known name.
func Describe(id string) string {
	if name, ok := names()[id]; ok {
		return fmt.Sprintf("%s (%s)", name, id)
	}
	return id
}
