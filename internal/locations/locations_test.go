package locations

import "testing"

func TestDescribe(t *testing.T) {
	tests := map[string]string{
		"2000":           "Bridgewatch (2000)",
		"2301":           "Bridgewatch Portal (2301)",
		"0007":           "Thetford Market (0007)",
		"3013-Auction2":  "Caerleon Market (3013-Auction2)",
		"BLACKBANK-2310": "Smuggler's Den (BLACKBANK-2310)",
		// Unknown IDs (a zone newer than our list, islands) stay as they are.
		"999999": "999999",
		"":       "",
	}
	for id, want := range tests {
		if got := Describe(id); got != want {
			t.Errorf("Describe(%q) = %q, want %q", id, got, want)
		}
	}
}
