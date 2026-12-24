package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_walker_cost_test.go pins #7913 (Config.BlockKeepsWalkerAtCost):
// the planeswalker a block keeps is priced with the mana-value floor a
// utility permanent has.

// ugin7913 is bot68's seed 6820002, turn 6, cut down: the bot on 37 with
// Ugin, the Spirit Dragon on 6 loyalty and a Forest that Nissa, Who
// Shakes the World made a 3/3 Elemental with vigilance and haste.
// Wildsear, Scouring Maw (6/6) attacks Ugin. cost is the walker's mana
// cost.
func ugin7913(t *testing.T, name, cost string) aiseat.Input {
	t.Helper()
	ugin := walkerCard(cardID(1), 0, name, 6)
	ugin.TypeLine = "Legendary Planeswalker — Ugin"
	ugin.ManaCost = cost
	forest := creature(cardID(2), 0, "Forest", 3, 3, keywords("vigilance", "haste"))
	forest.TypeLine = "Basic Land Creature — Forest Elemental"
	forest.ManaCost = ""
	forest.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "land:G", Label: "Add {G}", TapCost: true, Produced: "{G}"}}
	forest.Counters = map[string]int{"+1/+1": 3}
	wildsear := creature(cardID(900), 1, "Wildsear, Scouring Maw", 6, 6, tapped())
	wildsear.AttackingTarget = ugin.InstanceID
	v := newView([]protocol.PlayerView{newSeat(0, withLife(37)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(ugin, forest, wildsear), withTurn(6, 1, "declare_blockers"))
	return input(0, v, blockMove(t, 0, forest.InstanceID, wildsear.InstanceID), finishBlocksMove(0))
}

func TestTheForestChumpsToKeepAnEightManaUgin(t *testing.T) {
	in := ugin7913(t, "Ugin, the Spirit Dragon", "{8}")
	if d := decideWith(t, in, nil); d.Index != 0 {
		t.Fatalf("chose %q (%s); want the Forest in front of Wildsear to keep Ugin", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockKeepsWalkerAtCost = false })
	if got := chose(t, in, off); got != "No blocks" {
		t.Fatalf("switch off: chose %q (%s); want the old no-block for a flat-priced walker", got, off.Reason)
	}
}

// A two-mana walker's floor is no more than the flat Permanent, so the
// same board keeps the Forest home either way.
func TestACheapWalkerIsPricedAsBefore(t *testing.T) {
	in := ugin7913(t, "Jace, Cunning Castaway", "{1}{U}")
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockKeepsWalkerAtCost = false })
	if chose(t, in, on) != chose(t, in, off) || on.Reason != off.Reason {
		t.Fatalf("a two-mana walker moved: on %q (%s), off %q (%s)", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
}
