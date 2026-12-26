package heuristic

import (
	"strings"
	"testing"
)

// sacrifice_punisher_nocost_internal_test.go, #8391: data102's seed
// 10210303, round 8, seq 1859. Seat 0 has 8 poison under an opponent's
// Bloodroot Apothecary, and cracked a Clue for the tenth counter.

const clueAtEightPoison = "testdata/data102-clue-at-eight-poison.json.gz"

func TestClueCrackUnderApothecaryAtEightPoison(t *testing.T) {
	in := loadTestdataInput(t, clueAtEightPoison)
	if got := decideLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Clue:") {
		t.Errorf("at 8 poison under Bloodroot Apothecary: chose %q, want no Clue crack", got)
	}
	off := DefaultConfig()
	off.SacrificePoisonWithoutCost = false
	if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Clue:") {
		t.Errorf("switch off: chose %q, want the Clue crack as logged", got)
	}
}

// At no poison the crack is still priced below its flat +1.20: each
// crack costs two counters.
func TestClueCrackUnderApothecaryPaysItsPoison(t *testing.T) {
	in := loadTestdataInput(t, clueAtEightPoison)
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			in.View.Seats[i].Poison = 0
		}
	}
	on := NewWithConfig(DefaultConfig())
	offCfg := DefaultConfig()
	offCfg.SacrificePoisonWithoutCost = false
	off := NewWithConfig(offCfg)
	stOn, stOff := on.newState(in), off.newState(in)
	found := false
	for _, m := range in.Moves {
		if !strings.HasPrefix(m.Label, "Clue:") {
			continue
		}
		found = true
		if m.Cost != nil {
			t.Fatalf("%q carries a MoveCost; the window no longer tests #8391", m.Label)
		}
		vOn, _ := on.valueOf(stOn, m)
		vOff, _ := off.valueOf(stOff, m)
		if !(vOn < vOff) {
			t.Errorf("%q: %.2f with the switch, %.2f without; want the poison charged", m.Label, vOn, vOff)
		}
		if vOn <= suicideValue {
			t.Errorf("%q: refused at 0 poison (%.2f); only the tenth counter is", m.Label, vOn)
		}
	}
	if !found {
		t.Fatal("no Clue crack on offer")
	}
}

// Without a punisher on the board, nothing changes.
func TestClueCrackWithoutPunisherUnchanged(t *testing.T) {
	in := loadTestdataInput(t, clueAtEightPoison)
	cards := in.View.Battlefield.Cards[:0:0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Name != "Bloodroot Apothecary" {
			cards = append(cards, c)
		}
	}
	in.View.Battlefield.Cards = cards
	if got := decideLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Clue:") {
		t.Errorf("no Apothecary: chose %q, want the Clue crack", got)
	}
}
