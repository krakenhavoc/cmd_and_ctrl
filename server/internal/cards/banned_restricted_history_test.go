package cards

import (
	"strings"
	"testing"
)

// banned_restricted_history.json — S82 S11-15 (#6479, owner answer Q33
// (a)): the cards ever banned or restricted in a sanctioned Constructed
// format, the pool of Spike, Tournament Grinder.

func TestBannedRestrictedHistoryParsesAndEveryEntryIsSourced(t *testing.T) {
	h, err := BannedRestrictedHistoryFile()
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Cards) < 500 {
		t.Errorf("only %d cards: the history lost most of its rows", len(h.Cards))
	}
	if h.HistorySource == "" || h.FloorSource == "" || h.Built == "" {
		t.Error("the file must name its sources and when it was built")
	}
	for i := 1; i < len(h.Cards); i++ {
		a, b := h.Cards[i-1], h.Cards[i]
		if a.Name > b.Name || (a.Name == b.Name && a.OracleID >= b.OracleID) {
			t.Errorf("cards not in name order at %s / %s", a.Name, b.Name)
		}
	}
}

// The history covers cards banned once and later unbanned or rotated, in
// retired formats too, which current legalities cannot show.
func TestEverBannedOrRestrictedKnowsPastAndPresentBans(t *testing.T) {
	cases := []struct {
		name, oracleID string
		want           bool
	}{
		// Banned in Standard (2004), Modern (2011) and still in Legacy.
		{"Skullclamp", "65986c1b-8e51-4604-b685-d82fa7d1263a", true},
		// Banned in Modern 2013, unbanned 2018.
		{"Bloodbraid Elf", "3f0c9466-5ab9-4205-a84f-b4b27b5a678e", true},
		// Banned in Standard 1999 (Urza's block), restricted in Vintage.
		{"Memory Jar", "eb9c9a34-88a8-4afe-a053-806f6b29834f", true},
		// Restricted in Vintage since the first list.
		{"Black Lotus", "5089ec1a-f881-4d55-af14-5d996171203b", true},
		// Never banned or restricted in a Constructed format.
		{"Llanowar Elves", "68954295-54e3-4303-a6bc-fc4547a4e3a3", false},
		{"Spike, Tournament Grinder", "004b2032-0d29-4361-b9c8-a3c0c7b63e2c", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		if got := EverBannedOrRestricted(tc.oracleID); got != tc.want {
			t.Errorf("%s (%s): EverBannedOrRestricted = %v, want %v", tc.name, tc.oracleID, got, tc.want)
		}
	}
	if !EverBannedOrRestricted(strings.ToUpper("65986c1b-8e51-4604-b685-d82fa7d1263a")) {
		t.Error("the lookup should not care about the ID's case")
	}
}

func TestParseBannedRestrictedHistoryRefusesUnsourcedRows(t *testing.T) {
	bad := []string{
		`{"formats":["modern"],"cards":[{"oracle_id":"65986c1b-8e51-4604-b685-d82fa7d1263a","name":"Skullclamp","entries":[{"format":"modern","status":"banned","date":"2011-08-12","source":""}]}]}`,
		`{"formats":["modern"],"cards":[{"oracle_id":"65986c1b-8e51-4604-b685-d82fa7d1263a","name":"Skullclamp","entries":[{"format":"modern","status":"banned","date":"2011-08-12","source":"see the forums"}]}]}`,
		`{"formats":["modern"],"cards":[{"oracle_id":"65986c1b-8e51-4604-b685-d82fa7d1263a","name":"Skullclamp","entries":[{"format":"pioneer","status":"banned","date":"2011-08-12","source":"https://x"}]}]}`,
		`{"formats":["modern"],"cards":[{"oracle_id":"65986c1b-8e51-4604-b685-d82fa7d1263a","name":"Skullclamp","entries":[{"format":"modern","status":"legal","date":"2011-08-12","source":"https://x"}]}]}`,
		`{"formats":["modern"],"cards":[{"oracle_id":"65986c1b-8e51-4604-b685-d82fa7d1263a","name":"Skullclamp","entries":[{"format":"modern","status":"banned","date":"","source":"https://x"}]}]}`,
		`{"formats":["modern"],"cards":[{"oracle_id":"not-a-uuid","name":"Skullclamp","entries":[{"format":"modern","status":"banned","date":"2011-08-12","source":"https://x"}]}]}`,
	}
	for i, b := range bad {
		if _, err := ParseBannedRestrictedHistory([]byte(b)); err == nil {
			t.Errorf("case %d: parsed without error", i)
		}
	}
}
