package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// restriction_aura_test.go pins Config.RestrictionAuraSkipsRestricted
// (restriction_aura.go, #9304): a Pacifism does nothing to a creature that already
// can't attack or block.

func pacifismCard() protocol.CardView {
	c := creature(cardID(1), 0, "Pacifism", 0, 0)
	c.TypeLine = "Enchantment — Aura"
	c.ManaCost = "{1}{W}"
	restricts := []string{"cant_attack", "cant_block"}
	c.Purpose = &protocol.PurposeView{Aura: "harm", AuraRestricts: &restricts}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature can't attack or block."}}
	return c
}

// pacifismWindow offers a Pacifism at each of hosts, after a pass.
func pacifismWindow(t *testing.T, hosts ...protocol.CardView) aiseat.Input {
	t.Helper()
	pac := pacifismCard()
	moves := []legal.Move{passMove(0)}
	for _, h := range hosts {
		m := castMove(t, 0, pac.InstanceID, "Pacifism on "+h.Name)
		m.Params = mustJSON(t, map[string]any{"instance_id": pac.InstanceID, "from_zone": "hand",
			"targets": []map[string]string{cardTarget(h.InstanceID)}})
		moves = append(moves, m)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(pac)), newSeat(1)},
		withBattlefield(append(manaLands(2, 0, 90), hosts...)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, moves...)
}

func pacifiedGiant() protocol.CardView {
	c := creature(cardID(20), 1, "Pacified Giant", 5, 5)
	c.Restrictions = []string{"cant_attack", "cant_block"}
	return c
}

func TestASecondPacifismGoesElsewhere(t *testing.T) {
	dork := creature(cardID(22), 1, "Llanowar Elves", 1, 1)
	in := pacifismWindow(t, pacifiedGiant(), dork)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pacifism on Llanowar Elves" {
		t.Errorf("chose %q; the Giant already can't attack or block", got)
	}
	// #9336's switch prices the Giant at what Pacifism takes, nothing, too.
	off := withConfig(func(c *heuristic.Config) {
		c.RestrictionAuraSkipsRestricted = false
		c.RestrictionAuraPricesWhatItTakes = false
	})
	if got := chose(t, in, decide(t, off, in)); got != "Pacifism on Pacified Giant" {
		t.Errorf("switch off: chose %q; the test shows nothing", got)
	}
}

func TestPacifismIsHeldWithOnlyAPacifiedCreature(t *testing.T) {
	in := pacifismWindow(t, pacifiedGiant())
	if got := decide(t, heuristic.New(), in); got.Index != 0 {
		t.Errorf("chose %d (%s); want the Pacifism kept", got.Index, got.Reason)
	}
	// A defender can't attack, but Pacifism still stops its blocks: of
	// the bot's attacker, since #9336.
	wall := creature(cardID(21), 1, "Wall of Omens", 0, 4, keywords("defender"))
	wurm := []protocol.CardView{creature(cardID(40), 0, "Craw Wurm", 6, 4)}
	if got := decide(t, heuristic.New(), restrictionWindow(t, pacifismCard(), wurm, wall)); got.Index != 1 {
		t.Errorf("held the Pacifism from a wall it stops blocking: %s", got.Reason)
	}
	// A fresh creature still takes it.
	fresh := creature(cardID(23), 1, "Hill Giant", 5, 5)
	if got := decide(t, heuristic.New(), pacifismWindow(t, fresh)); got.Index != 1 {
		t.Errorf("held the Pacifism from a fresh 5/5: %s", got.Reason)
	}
}
