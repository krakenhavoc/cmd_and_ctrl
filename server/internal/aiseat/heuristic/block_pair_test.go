package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_pair_test.go pins #6701 (Config.BlockPairKills): the first of
// two blockers that kill an attacker neither kills alone.

// judged-0ee25883-1043-s0: Aurelia (4/4 flying, a commander) attacks a
// seat on 22 with Angelic Field Marshal (3/3) and Righteous Valkyrie
// (2/4) untapped. Either alone dies for 4 life; together they kill her.
func TestADoubleBlockKillsTheCommander(t *testing.T) {
	aurelia := creature(cardID(900), 1, "Aurelia, the Law Above", 4, 4, keywords("flying", "vigilance"))
	aurelia.IsCommander = true
	aurelia.Tapped = true
	aurelia.AttackingTarget = seatID(0).String()
	marshal := creature(cardID(1), 0, "Angelic Field Marshal", 3, 3, keywords("flying"))
	valkyrie := creature(cardID(2), 0, "Righteous Valkyrie", 2, 4, keywords("flying"))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(22)), newSeat(1)},
		withBattlefield(aurelia, marshal, valkyrie), withTurn(9, 1, "declare_blockers"))
	in := input(0, v,
		blockMove(t, 0, marshal.InstanceID, aurelia.InstanceID),
		blockMove(t, 0, valkyrie.InstanceID, aurelia.InstanceID),
		finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") || !strings.Contains(d.Reason, "double block") {
		t.Fatalf("chose %q (%s); want the first half of the double block on Aurelia", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockPairKills = false })
	if got := chose(t, in, off); strings.HasPrefix(got, "Block") {
		t.Fatalf("knob off: chose %q (%s); want the old no-block", got, off.Reason)
	}
}

// With only one of the two untapped there is no pair, and the lone
// chump at 22 life is still declined.
func TestNoPairNoChump(t *testing.T) {
	aurelia := creature(cardID(900), 1, "Aurelia, the Law Above", 4, 4, keywords("flying", "vigilance"))
	aurelia.IsCommander = true
	aurelia.Tapped = true
	aurelia.AttackingTarget = seatID(0).String()
	marshal := creature(cardID(1), 0, "Angelic Field Marshal", 3, 3, keywords("flying"))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(22)), newSeat(1)},
		withBattlefield(aurelia, marshal), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, marshal.InstanceID, aurelia.InstanceID), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want no block", got, d.Reason)
	}
}

// judged-1869fead-2467-s2 at a readable size: Frog Lizard (3/3) attacks
// a seat on 5 whose 4/4 kills it and lives, and whose 1/3 chumps it. The
// attacking player has Grave Pact and Dictate of Erebos, doubled by Teysa
// Karlov, so the Lizard's death costs the bot all three of its creatures;
// the chump costs one.
func TestABlockThatKillsPaysForGravePact(t *testing.T) {
	lizard := creature(cardID(900), 1, "Frog Lizard", 3, 3)
	lizard.Tapped = true
	lizard.AttackingTarget = seatID(0).String()
	edict := func(id string, name string) protocol.CardView {
		c := protocol.CardView{InstanceID: id, Name: name, Controller: seatID(1).String(), Owner: seatID(1).String(), TypeLine: "Enchantment"}
		c.AbilityRows = []protocol.AbilityRowView{{
			Kind: "triggered", Label: "Each other player sacrifices a creature",
			Purpose: &protocol.PurposeView{DeathPayoff: true, Answers: &[]string{"remove"}},
		}}
		return c
	}
	teysa := creature(cardID(903), 1, "Teysa Karlov", 2, 4)
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	fractal := creature(cardID(1), 0, "Fractal", 4, 4)
	fractal.IsToken = true
	kessig := creature(cardID(2), 0, "Kessig Flamebreather", 1, 3)
	thermo := creature(cardID(3), 0, "Thermo-Alchemist", 0, 3)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(5)), newSeat(1)},
		withBattlefield(lizard, edict(cardID(901), "Grave Pact"), edict(cardID(902), "Dictate of Erebos"), teysa, fractal, kessig, thermo),
		withTurn(9, 1, "declare_blockers"))
	in := input(0, v,
		blockMove(t, 0, fractal.InstanceID, lizard.InstanceID),
		blockMove(t, 0, kessig.InstanceID, lizard.InstanceID),
		blockMove(t, 0, thermo.InstanceID, lizard.InstanceID),
		finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") || strings.Contains(got, fractal.InstanceID) {
		t.Fatalf("chose %q (%s); want a chump that does not kill the Lizard", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockDeathPunish = false })
	if got := chose(t, in, off); !strings.Contains(got, fractal.InstanceID) {
		t.Fatalf("knob off: chose %q (%s); want the old Fractal block", got, off.Reason)
	}
}
