package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stormOrCreature is seat 0's precombat main on turn 8 with lands
// untapped Mountains, Grapeshot (storm) aimed at seat 1 and a creature
// in hand. Grapeshot's move comes first.
func stormOrCreature(t *testing.T, lands int, storm int, body protocol.CardView) aiseat.Input {
	t.Helper()
	targets := []protocol.TargetPurposeView{{Slot: 0, Damage: 1}}
	shot := sorcery(cardID(1), 0, "Grapeshot", "{1}{R}", &protocol.PurposeView{Storm: storm, Targets: &targets})
	seat := newSeat(0, withHand(shot, body))
	v := newView(
		[]protocol.PlayerView{seat, newSeat(1, withLife(3))},
		withBattlefield(manaLands(lands, 0, 100)...),
		withTurn(8, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, shot.InstanceID, "Cast Grapeshot targeting Seat1", playerTarget(1)),
		castMove(t, 0, body.InstanceID, "Cast "+body.Name))
}

func withoutStormLast() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PlanStormLast = false
	return c
}

// Seed 13840013 round 8 in small: Grapeshot is the best single move, a
// creature is on offer too, and the mana pays for both. The creature goes
// first, so Grapeshot is cast with a storm count of one.
func TestStormSpellWaitsForTheCastItCopiesFor(t *testing.T) {
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	in := stormOrCreature(t, 6, 1, bear)
	if got := topChosenLabel(t, withoutStormLast(), in); got != "Cast Grapeshot targeting Seat1" {
		t.Skipf("switch off chose %q: the position no longer has Grapeshot as the best single move", got)
	}
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != "Cast Bear" {
		t.Errorf("chose %q; want Cast Bear before the storm spell", got)
	}
}

// With mana for only one of them, the storm spell keeps its place.
func TestStormSpellWithoutManaForBothKeepsItsPlace(t *testing.T) {
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	in := stormOrCreature(t, 3, 1, bear)
	if got, off := topChosenLabel(t, heuristic.DefaultConfig(), in), topChosenLabel(t, withoutStormLast(), in); got != off {
		t.Errorf("chose %q, switch off %q; want the same move with mana for one cast", got, off)
	}
}

// A spell without storm is not moved behind anything.
func TestSpellWithoutStormKeepsItsPlace(t *testing.T) {
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	in := stormOrCreature(t, 6, 0, bear)
	if got, off := topChosenLabel(t, heuristic.DefaultConfig(), in), topChosenLabel(t, withoutStormLast(), in); got != off {
		t.Errorf("chose %q, switch off %q; want the same move for a spell without storm", got, off)
	}
}
