package deck

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// #8798: brackets that are part of a card's name are not a printing.
func TestBracketsInACardsOwnName(t *testing.T) {
	idx := cards.NewIndex()
	add := func(name, set, number string) {
		idx.Put(cards.Card{ID: uuid.New(), OracleID: uuid.New(), Name: name, SetCode: set, CollectorNo: number, TypeLine: "Artifact", SetType: "funny"})
	}
	names := []string{
		"B.F.M. (Big Furry Monster)", "B.O.B. (Bevy of Beebles)", "Erase (Not the Urza's Legacy One)",
		"Fear (split card) // Loathing", "Hazmat Suit (Used)", "Need for Speed (Not the Odyssey One)",
	}
	for _, n := range names {
		add(n, "unh", "10")
	}
	add("Erase", "ulg", "7")
	add("Sol Ring", "c21", "243")

	resolve := func(line string) (*List, string) {
		t.Helper()
		entries, err := ParseText("Mainboard:\n" + line + "\n")
		if err != nil || len(entries) != 1 {
			t.Fatalf("%q parsed as %+v, %v", line, entries, err)
		}
		list, err := Resolve(idx, "x", entries)
		if err != nil {
			t.Errorf("%q: %v", line, err)
			return nil, ""
		}
		return list, list.Mainboard[0].Name
	}
	for _, n := range names {
		for _, tail := range []string{"", " (UNH) 10", " (UNH) 10 *F*", " (UNH) 10 [Fun]"} {
			list, got := resolve("1 " + n + tail)
			if got != n {
				t.Errorf("%q resolved to %q", n+tail, got)
				continue
			}
			if tail != "" && list.Mainboard[0].CollectorNo != "10" {
				t.Errorf("%q lost its printing", n+tail)
			}
			entries, err := ParseText(list.Text())
			if err != nil {
				t.Fatal(err)
			}
			again, err := Resolve(idx, "x", entries)
			if err != nil || len(again.Mainboard) != 1 || again.Mainboard[0].Name != n {
				t.Errorf("%q did not survive its own text %q: %v", n, list.Text(), err)
			}
		}
	}
	for line, want := range map[string]string{
		"1 Erase": "Erase", "1 Erase (ULG) 7": "Erase", "1 Erase (my note)": "Erase",
		"1 Sol Ring (C21)": "Sol Ring", "1 Sol Ring (C21) 243 (my note)": "Sol Ring",
	} {
		if _, got := resolve(line); got != want {
			t.Errorf("%q resolved to %q, want %q", line, got, want)
		}
	}
}
