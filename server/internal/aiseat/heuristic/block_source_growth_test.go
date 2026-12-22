package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_source_growth_test.go pins Config.BlockSourceGrowth
// (block_growth.go, #7141) on a board cut down from blocks1's t13w07
// (seed 142305, round 12, seat 1, jund-landfall): a 1/1 Elenda, the Dusk
// Rose and a Soldier token attack under their controller's Teysa Karlov.
// The bot's Evolution Sage (3/2) kills either and lives. The Soldier's
// death puts two +1/+1 counters on Elenda (Teysa doubles her trigger);
// killing her while she is 1/1 leaves two 1/1 Vampires.

func elendaRow(power, toughness int) protocol.CardView {
	elenda := creature(cardID(900), 1, "Elenda, the Dusk Rose", power, toughness, keywords("lifelink"))
	elenda.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Whenever another creature dies, put a +1/+1 counter on Elenda.",
			Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, SourceCounters: 1}},
		{Kind: "triggered", Dies: true, Label: "When Elenda dies, create X 1/1 white Vampire creature tokens with lifelink, where X is Elenda's power.",
			Purpose: &protocol.PurposeView{Fires: "self_dies", TokensCounted: "source_power", CreatureTokenPower: 1, CreatureTokenToughness: 1}},
	}
	return elenda
}

func elendaBoard(power, toughness int) blockTable {
	teysa := creature(cardID(902), 1, "Teysa Karlov", 2, 4, tapped())
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	return blockTable{
		life:      30,
		attackers: []protocol.CardView{asToken(creature(cardID(901), 1, "Soldier", 1, 1)), elendaRow(power, toughness)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Evolution Sage", 3, 2)},
		others:    []protocol.CardView{teysa},
		opp:       []seatOpt{withHandCount(2)},
	}
}

func TestTheSageKillsASmallElenda(t *testing.T) {
	b := elendaBoard(1, 1)
	if got := b.decide(t, nil); got != "Block Elenda, the Dusk Rose with Evolution Sage" {
		t.Fatalf("a 1/1 Elenda: chose %q; want the Sage on Elenda", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockSourceGrowth = false }); got != "Block Soldier with Evolution Sage" {
		t.Fatalf("switch off: chose %q; want the old block of the Soldier", got)
	}
}

// A 3/3 Elenda trades with the Sage and leaves six Vampires under
// Teysa: the growth the Soldier's death feeds does not make that trade.
func TestABigElendaIsNotBlockedForHerTokens(t *testing.T) {
	b := elendaBoard(3, 3)
	if got := b.decide(t, nil); got == "Block Elenda, the Dusk Rose with Evolution Sage" {
		t.Fatalf("a 3/3 Elenda: chose %q; want no trade into six tokens", got)
	}
}
