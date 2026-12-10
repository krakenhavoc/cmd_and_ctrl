package deck

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// S82 seam S8-39 (owner answer Q21 c): a deck entry can be marked foil,
// and the mark is carried into the game as a printed fact.

func TestParseTextReadsTheFoilMark(t *testing.T) {
	entries, err := ParseText("Commander:\n1 Atraxa, Praetors' Voice (2X2) 190 *F* *CMDR*\n\nMainboard:\n1 Sol Ring (C21) 263 *F*\n1 Arcane Signet *E*\n1 Command Tower (C21) 284\n1 Island *f*\n")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"Atraxa, Praetors' Voice": true, "Sol Ring": true, "Arcane Signet": true, "Command Tower": false, "Island": true}
	if len(entries) != len(want) {
		t.Fatalf("%d entries, want %d: %+v", len(entries), len(want), entries)
	}
	for _, e := range entries {
		foil, ok := want[e.Name]
		if !ok {
			t.Errorf("unexpected name %q (a mark left on the name?)", e.Name)
			continue
		}
		if e.Foil != foil {
			t.Errorf("%s: Foil %v, want %v", e.Name, e.Foil, foil)
		}
	}
	if entries[0].SetCode != "2X2" || entries[0].CollectorNo != "190" || !entries[0].IsCommander {
		t.Errorf("the commander row lost its printing or marker: %+v", entries[0])
	}
}

func TestParseMoxfieldAndArchidektReadTheFinish(t *testing.T) {
	_, mox, err := ParseMoxfield([]byte(`{"name":"D","boards":{"mainboard":{"cards":{
		"a":{"quantity":1,"finish":"foil","card":{"name":"Sol Ring"}},
		"b":{"quantity":1,"finish":"etched","card":{"name":"Arcane Signet"}},
		"c":{"quantity":1,"isFoil":true,"card":{"name":"Mind Stone"}},
		"d":{"quantity":1,"finish":"nonFoil","card":{"name":"Island"}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range mox {
		if want := e.Name != "Island"; e.Foil != want {
			t.Errorf("moxfield %s: Foil %v, want %v", e.Name, e.Foil, want)
		}
	}
	_, arch, err := ParseArchidekt([]byte(`{"name":"D","cards":[
		{"quantity":1,"modifier":"Foil","categories":[],"card":{"oracleCard":{"name":"Sol Ring"}}},
		{"quantity":1,"modifier":"Normal","categories":[],"card":{"oracleCard":{"name":"Island"}}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(arch) != 2 {
		t.Fatalf("archidekt entries %+v", arch)
	}
	for _, e := range arch {
		if want := e.Name == "Sol Ring"; e.Foil != want {
			t.Errorf("archidekt %s: Foil %v, want %v", e.Name, e.Foil, want)
		}
	}
}

// Resolve puts the mark on the copies of its row only, ToGameCard stamps
// it on game.Card.Printed, and Text writes it back so a saved list keeps it.
func TestFoilMarkReachesTheGameCardAndTheSavedList(t *testing.T) {
	idx := cards.NewIndex()
	idx.Put(collectionIndexCard("Sol Ring", "Artifact", "normal", true))
	idx.Put(collectionIndexCard("Island", "Basic Land — Island", "normal", true))
	list, err := Resolve(idx, "D", []Entry{
		{Name: "Sol Ring", Count: 1, Foil: true},
		{Name: "Island", Count: 2, Foil: true},
		{Name: "Island", Count: 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	foils := 0
	for _, c := range list.Mainboard {
		g := toGameCard(c, false)
		if g.PrintedFoil() != c.Foil {
			t.Errorf("%s: game card foil %v, list copy foil %v", c.Name, g.PrintedFoil(), c.Foil)
		}
		if c.Foil {
			foils++
		}
	}
	if foils != 3 {
		t.Errorf("%d foil copies, want 3", foils)
	}
	text := list.Text()
	if !strings.Contains(text, "1 Sol Ring *F*\n") || !strings.Contains(text, "2 Island *F*\n") || !strings.Contains(text, "3 Island\n") {
		t.Errorf("saved list lost the foil mark:\n%s", text)
	}
	back, err := ParseText(text)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range back {
		if e.Foil {
			n += e.Count
		}
	}
	if n != 3 {
		t.Errorf("re-parsed list has %d foil copies, want 3", n)
	}
	if got := toGameCard(cards.Card{Name: "Bare"}, false); got.PrintedFoil() {
		t.Error("an unmarked bare card reads as foil")
	}
}
