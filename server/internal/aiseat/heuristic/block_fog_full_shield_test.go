package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_fog_full_shield_test.go pins Config.HeldFogReadsFullShields
// (block_fog.go, #9884) on the board of data147's seed 14711402, round
// 12. mkc-blame-game was on 7 life, with Take the Bait ({2}{R}{W}) in
// hand and four sources that pay it. A swing far past lethal came at it.
// It chumped Scion of Calamity with Nelly Borca, its commander, then cast
// Take the Bait, which prevented all the combat damage anyway.

func fullShieldsOff(c *heuristic.Config) { c.HeldFogReadsFullShields = false }

// baitBlock decides seat 0's first block on the seed's board, cut down:
// Nelly home and untapped, Scion of Calamity (4/4) and Zacama (9/9)
// attacking, and four lands that each make R or W.
func baitBlock(t *testing.T, tweak func(*heuristic.Config)) string {
	t.Helper()
	attacker := func(id, name string, p, tough int) protocol.CardView {
		c := creature(id, 1, name, p, tough)
		c.Tapped = true
		c.AttackingTarget = seatID(0).String()
		return c
	}
	scion := attacker(cardID(900), "Scion of Calamity", 4, 4)
	zacama := attacker(cardID(901), "Zacama, Primal Calamity", 9, 9)
	nelly := creature(cardID(1), 0, "Nelly Borca, Impulsive Accuser", 1, 4)
	nelly.IsCommander = true
	bf := []protocol.CardView{scion, zacama, nelly}
	for i := 0; i < 4; i++ {
		l := land(cardID(700+i), 0)
		l.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{R|W}"}}
		bf = append(bf, l)
	}
	// takeTheBait (shield_extras_test.go) declares `prevent` and
	// ShieldsController, plus `combat_grant`, which isShieldSpell's
	// defensiveAnswerOnly turns away.
	me := newSeat(0, withLife(7), withHand(takeTheBait(cardID(50))))
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(12, 1, "declare_blockers"))
	names := []string{"Block Scion of Calamity with Nelly", "Block Zacama with Nelly", "No blocks"}
	d := decideWith(t, input(0, v,
		blockMove(t, 0, nelly.InstanceID, scion.InstanceID),
		blockMove(t, 0, nelly.InstanceID, zacama.InstanceID),
		finishBlocksMove(0)), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// Take the Bait in hand, with the mana to cast it, keeps the commander
// home: the shield, not a chump, answers the lethal swing. With the
// switch off the shield is invisible to the block, and Nelly chumps.
func TestTakeTheBaitInHandKeepsTheCommanderFromChumping(t *testing.T) {
	if got := baitBlock(t, nil); got != "No blocks" {
		t.Fatalf("Take the Bait in hand at 7 life: chose %q; want No blocks", got)
	}
	if got := baitBlock(t, fullShieldsOff); got == "No blocks" {
		t.Fatalf("switch off: chose %q; want a chump (the shield unseen by the block)", got)
	}
}
