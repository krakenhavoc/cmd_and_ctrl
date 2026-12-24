package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_drain_sweep_test.go pins #7639's two switches:
// Config.BlockSweepPaysDeaths and Config.BlockReadsDeathDrains.

// judged-7c00e4d3-925-s1 cut down: with a Wrath in hand for next turn and
// Blood Artist out, a Vampire token's death is paid either way, so Pawn of
// Ulamog kills the Goblin and lives. A sweep that exiles pays no death, so
// the credit stays whole and the two blocks tie as before.
func TestASweptBlockersDeathIsPaidByTheSweep(t *testing.T) {
	board := func(how string) aiseat.Input {
		gob := creature(cardID(900), 2, "Goblin", 1, 1, tapped(), attacking(0))
		gob.IsToken = true
		vamp := creature(cardID(1), 0, "Vampire", 1, 1)
		vamp.IsToken = true
		pawn := creature(cardID(2), 0, "Pawn of Ulamog", 2, 2)
		pawn.ManaCost = "{1}{B}{B}"
		artist := creature(cardID(3), 0, "Blood Artist", 0, 1, tapped())
		artist.ManaCost = "{1}{B}"
		artist.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Drain 1", Purpose: &protocol.PurposeView{
			DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1,
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}}
		cards := append([]protocol.CardView{gob, vamp, pawn, artist}, bigArmy(2, 4, 910)...)
		for i := 0; i < 5; i++ {
			l := land(cardID(20+i), 0)
			l.ManaAbilities = []protocol.ManaAbilityView{{Label: "Add {W}", TapCost: true, Produced: "{W}"}}
			cards = append(cards, l)
		}
		wrath := wrathOfGod(cardID(40), 0)
		wrath.Purpose.Sweep.How = how
		v := newView([]protocol.PlayerView{newSeat(0, withLife(36), withHand(wrath)), newSeat(1), newSeat(2)},
			withBattlefield(cards...), withTurn(18, 2, "declare_blockers"))
		return input(0, v,
			blockMove(t, 0, vamp.InstanceID, gob.InstanceID),
			blockMove(t, 0, pawn.InstanceID, gob.InstanceID),
			finishBlocksMove(0))
	}
	off := func(c *heuristic.Config) { c.BlockSweepPaysDeaths = false }
	if d := decideWith(t, board("destroy"), nil); d.Index != 1 {
		t.Errorf("chose move %d (%s); want Pawn of Ulamog", d.Index, d.Reason)
	}
	if d := decideWith(t, board("destroy"), off); d.Index != 0 {
		t.Errorf("switch off: chose move %d (%s); want the old Vampire block", d.Index, d.Reason)
	}
	on, was := decideWith(t, board("exile"), nil), decideWith(t, board("exile"), off)
	if on.Index != was.Index || on.Reason != was.Reason {
		t.Errorf("an exiling sweep: move %d (%s) with the switch, %d (%s) without; want no change", on.Index, on.Reason, was.Index, was.Reason)
	}
}

// At 13 facing 2, a chump buys little until an opponent's doubled death
// drains (4 a death) leave the 11 inside BlockChumpLife. Not at 30 life,
// nor with no creature to die, and the bot's own drains do not count.
func TestAStandingDeathDrainMakesACombatDesperate(t *testing.T) {
	board := func(life, drainer int, bodies bool) aiseat.Input {
		atk := creature(cardID(900), 1, "Satoru Umezawa", 2, 4, tapped(), attacking(0))
		myr := creature(cardID(1), 0, "Myr", 1, 1)
		myr.IsToken = true
		drain := []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 1",
			Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1}}}
		cards := []protocol.CardView{atk, myr}
		for i := 0; i < 2; i++ {
			b := creature(cardID(910+i), drainer, "Bastion of Remembrance", 0, 0)
			b.TypeLine, b.AbilityRows = "Enchantment", drain
			cards = append(cards, b)
		}
		teysa := creature(cardID(920), drainer, "Teysa Karlov", 2, 4, tapped())
		teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
		if !bodies {
			teysa.TypeLine = "Legendary Enchantment"
		}
		cards = append(cards, teysa)
		v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2)},
			withBattlefield(cards...), withTurn(25, 1, "declare_blockers"))
		return input(0, v, blockMove(t, 0, myr.InstanceID, atk.InstanceID), finishBlocksMove(0))
	}
	off := func(c *heuristic.Config) { c.BlockReadsDeathDrains = false }
	for _, tc := range []struct {
		name string
		in   aiseat.Input
		want int
	}{
		{"drained", board(13, 2, true), 0},
		{"at 30 life", board(30, 2, true), 1},
		{"nothing to die", board(13, 2, false), 1},
	} {
		if d := decideWith(t, tc.in, nil); d.Index != tc.want {
			t.Errorf("%s: chose move %d (%s); want %d", tc.name, d.Index, d.Reason, tc.want)
		}
	}
	if d := decideWith(t, board(13, 2, true), off); d.Index != 1 {
		t.Errorf("switch off: chose move %d (%s); want the Myr kept home", d.Index, d.Reason)
	}
	// The bot's own drains pay for the Myr's death; the switch adds nothing.
	mine := board(13, 0, true)
	if on, was := decideWith(t, mine, nil), decideWith(t, mine, off); on.Index != was.Index || on.Reason != was.Reason {
		t.Errorf("my own drains: move %d (%s) with the switch, %d (%s) without; want no change", on.Index, on.Reason, was.Index, was.Reason)
	}
}
