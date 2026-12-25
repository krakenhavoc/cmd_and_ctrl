package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_far_test.go covers Config.LookPickFarDiscount (#7623): a card
// taken from a look into hand that is far from castable is discounted for
// each mana past the next land drop or two.

// onyxLook is Professor Onyx's +1 at four Swamps in the bot's main phase,
// with the given options and a Forest in hand.
func onyxLook(t *testing.T, opts ...protocol.CardView) aiseat.Input {
	t.Helper()
	ch := libraryChoice("look", "Professor Onyx — put one of them into your hand", 1, 1, opts...)
	forest := manaLand(cardID(20), 0, "Forest", "Basic Land — Forest", "{G}")
	return pickOne(t, newSeat(0, withLibrary(opts...), withHand(forest)), swamps(4, 30), "precombat_main", ch)
}

func lookFarOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.LookPickFarDiscount = false })
}

// bot48 (#7623, seed 7880005, turn 5): at four lands the look took an
// 11-mana Worldspine Wurm over Nightmare Shepherd, castable now. With the
// switch it takes the Shepherd; off it takes the Wurm, as on develop.
func TestALookPassesAnElevenDropAtFourLands(t *testing.T) {
	wurm := creature(cardID(1), 0, "Worldspine Wurm", 15, 15, withCost("{8}{G}{G}{G}"), keywords("trample"))
	shepherd := creature(cardID(2), 0, "Nightmare Shepherd", 4, 4, withCost("{2}{B}{B}"), keywords("flying"))
	in := onyxLook(t, wurm, shepherd)
	checkPick(t, in, heuristic.New(), "take Nightmare Shepherd")
	checkPick(t, in, lookFarOff(), "take Worldspine Wurm")
}

// Guard: a card at most two mana short, counting the Forest in hand, keeps
// the one step it had, so the pick is the same with the switch off.
func TestALookKeepsTheNearBigCard(t *testing.T) {
	big := creature(cardID(1), 0, "Thragtusk", 5, 3, withCost("{4}{G}"))
	elf := creature(cardID(2), 0, "Elvish Visionary", 1, 1, withCost("{1}{G}"))
	in := onyxLook(t, big, elf)
	on := chose(t, in, decide(t, heuristic.New(), in))
	off := chose(t, in, decide(t, lookFarOff(), in))
	if on != off || on != "take Thragtusk" {
		t.Errorf("near pick: %q on, %q off; want Thragtusk both ways", on, off)
	}
}

func TestLookPickFarDiscountIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().LookPickFarDiscount {
		t.Error("DefaultConfig: LookPickFarDiscount off")
	}
	if heuristic.BaselineConfig().LookPickFarDiscount {
		t.Error("BaselineConfig: LookPickFarDiscount on")
	}
}
