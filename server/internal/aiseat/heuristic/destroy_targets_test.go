package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// destroy_targets_test.go is #6699's Config.PriceDestroyIndestructible:
// a destroy trigger's pick of an indestructible permanent does nothing.

func noDestroyIndestructible() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceDestroyIndestructible = false
	return heuristic.NewWithConfig(c)
}

func indestructibleGod(id string, controller int) protocol.CardView {
	return creature(id, controller, "Purphoros, God of the Forge", 6, 5, func(c *protocol.CardView) {
		c.TypeLine = "Legendary Enchantment Creature — God"
		c.ManaCost = "{3}{R}"
		c.Abilities = []string{"indestructible"}
	})
}

// slimeView is Acidic Slime's "destroy target artifact, enchantment, or
// land" trigger, the bot's own, over the given permanents.
func slimeView(slime string, key string, bf ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...),
		withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "slime", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "target artifact, enchantment, or land",
			Source: slime, SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
}

// The four judged windows: Acidic Slime's destroy at Purphoros does
// nothing, so it takes the opponent's Sol Ring. Off, it goes to
// Purphoros, the costlier permanent.
func TestADestroyTriggerSkipsAnIndestructiblePermanent(t *testing.T) {
	slime := creature(cardID(1), 0, "Acidic Slime", 2, 2)
	god := indestructibleGod(cardID(2), 1)
	ring := artifact(cardID(3), 1, "Sol Ring")
	key := slime.InstanceID + "|triggered|0|Acidic Slime — destroy target permanent|step0"
	in := input(0, slimeView(slime.InstanceID, key, slime, god, ring),
		choiceMove(t, 0, "slime", "destroy Purphoros", map[string]any{"target": cardTarget(god.InstanceID)}),
		choiceMove(t, 0, "slime", "destroy Sol Ring", map[string]any{"target": cardTarget(ring.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "destroy Sol Ring" {
		t.Errorf("the heuristic chose %q, want the Sol Ring it can destroy", got)
	}
	if got := chose(t, in, decide(t, noDestroyIndestructible(), in)); got != "destroy Purphoros" {
		t.Errorf("with PriceDestroyIndestructible off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With only its own land beside the God, the destroy that does nothing
// is the better answer than destroying its own land.
func TestADestroyTriggerPrefersNothingToItsOwnLand(t *testing.T) {
	slime := creature(cardID(1), 0, "Acidic Slime", 2, 2)
	god := indestructibleGod(cardID(2), 1)
	mine := land(cardID(3), 0)
	key := slime.InstanceID + "|triggered|0|Acidic Slime — destroy target permanent|step0"
	in := input(0, slimeView(slime.InstanceID, key, slime, god, mine),
		choiceMove(t, 0, "slime", "destroy Purphoros", map[string]any{"target": cardTarget(god.InstanceID)}),
		choiceMove(t, 0, "slime", "destroy own Mountain", map[string]any{"target": cardTarget(mine.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "destroy Purphoros" {
		t.Errorf("the heuristic chose %q, want the pick that costs it nothing", got)
	}
}

// An exile is not a destroy: Purphoros keeps its price.
func TestAnExileTriggerStillTakesTheIndestructiblePermanent(t *testing.T) {
	src := creature(cardID(1), 0, "Banisher Priest", 2, 2)
	god := indestructibleGod(cardID(2), 1)
	ring := artifact(cardID(3), 1, "Sol Ring")
	key := src.InstanceID + "|triggered|0|Banisher Priest — exile target permanent an opponent controls|step0"
	in := input(0, slimeView(src.InstanceID, key, src, god, ring),
		choiceMove(t, 0, "slime", "exile Purphoros", map[string]any{"target": cardTarget(god.InstanceID)}),
		choiceMove(t, 0, "slime", "exile Sol Ring", map[string]any{"target": cardTarget(ring.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "exile Purphoros" {
		t.Errorf("the heuristic chose %q, want Purphoros, which an exile removes", got)
	}
}
