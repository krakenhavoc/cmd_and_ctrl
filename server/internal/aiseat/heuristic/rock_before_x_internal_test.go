package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_before_x_internal_test.go, #9984: data154's logged window (seed
// 15401006, turn 8), Old Stickfingers for X=2 with Sol Ring on offer.

const rockBeforeXWindow = "testdata/data154-stickfingers-before-sol-ring.json.gz"

func TestRockBeforeXCastsSolRingFirst(t *testing.T) {
	in := loadTestdataInput(t, rockBeforeXWindow)
	if got := decideLabel(t, DefaultConfig(), in); got != "Cast Sol Ring" {
		t.Errorf("chose %q, want Sol Ring before the X spell", got)
	}
	off := DefaultConfig()
	off.RockBeforeX = false
	if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Cast Old Stickfingers for X=2") {
		t.Errorf("switch off: chose %q, want Old Stickfingers for X=2 as logged", got)
	}
}

// A rock that makes no more than it costs adds nothing to X.
func TestRockBeforeXNotForARockThatOnlyPaysForItself(t *testing.T) {
	in := loadTestdataInput(t, rockBeforeXWindow)
	for i := range in.View.Seats {
		hand := in.View.Seats[i].Hand.Cards
		for j := range hand {
			if hand[j].Name != "Sol Ring" {
				continue
			}
			hand[j].ManaAbilities = append(hand[j].ManaAbilities[:0:0], hand[j].ManaAbilities...)
			for k := range hand[j].ManaAbilities {
				hand[j].ManaAbilities[k].Produced = "{C}"
			}
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Cast Old Stickfingers") {
		t.Errorf("chose %q, want the X spell: a one-mana rock that makes one adds nothing", got)
	}
}

// A rock that enters tapped makes nothing this turn.
func TestRockBeforeXNotForARockThatEntersTapped(t *testing.T) {
	in := loadTestdataInput(t, rockBeforeXWindow)
	for i := range in.View.Seats {
		hand := in.View.Seats[i].Hand.Cards
		for j := range hand {
			if hand[j].Name == "Sol Ring" {
				hand[j].AbilityRows = append(hand[j].AbilityRows, protocol.AbilityRowView{Kind: "static", Label: "Enters tapped."})
			}
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Cast Old Stickfingers") {
		t.Errorf("chose %q, want the X spell: a tapped rock adds nothing to X", got)
	}
}

func TestUnitsAddedMatchesEachUnitOnce(t *testing.T) {
	got := unitsAdded([]manaUnit{manaB, manaG, manaC}, []manaUnit{manaC, manaB, manaC, manaG, manaC})
	if len(got) != 2 || got[0] != manaC || got[1] != manaC {
		t.Errorf("unitsAdded = %v, want two {C}", got)
	}
}
