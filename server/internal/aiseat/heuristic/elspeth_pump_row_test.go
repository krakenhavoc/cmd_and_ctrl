package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// elspeth_pump_row_test.go pins #9794 (bot284): Elspeth, Knight-Errant's
// "+1: Target creature gets +3/+3 and gains flying until end of turn" is
// priced by the attack it opens (temporary_effect.go, pumpAttackGain) once
// its row declares the printed Pump. Without the amount the gain was 0, so
// in 60 heads-up Oathbreaker games the bot made a Soldier every one of 88
// times it activated Elspeth (the pump was on offer in 178 windows).

const (
	elspethSoldierRow = "+1: Create a 1/1 white Soldier creature token."
	elspethPumpRow    = "+1: Target creature gets +3/+3 and gains flying until end of turn."
)

// elspethPumpBoard is the bot's precombat main phase heads-up, with Elspeth on
// 4 loyalty and a 2/2 (`bear`), against an opponent on `life` with an
// untapped 2/2 on the ground. `declared` is whether the pump row declares
// its +3/+3 and flying, as the catalog now does.
func elspethPumpBoard(t *testing.T, life int, bear protocol.CardView, declared bool) aiseat.Input {
	t.Helper()
	pump := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "benefit"}}}
	if declared {
		(*pump.Targets)[0].Pump = &protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"flying"}}
	}
	w := walker(cardID(1), 4,
		protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: elspethSoldierRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(1),
			Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}},
		protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: elspethPumpRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(1),
			Purpose: pump})
	w.Name = "Elspeth, Knight-Errant"
	wall := creature(cardID(5), 1, "Grizzly Bears", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life))},
		withBattlefield(w, bear, wall), withTurn(7, 0, "precombat_main"))
	withUpcoming("begin_combat", "declare_attackers", "combat_damage", "postcombat_main", "end")(&v)
	return input(0, v, passMove(0),
		loyaltyMove(t, w, 0, 1, elspethSoldierRow),
		loyaltyMove(t, w, 1, 1, elspethPumpRow, cardTarget(bear.InstanceID)))
}

// The +3/+3 flier is the kill: a 2/2 becomes a 5/5 over a ground blocker,
// at an opponent on 5.
func TestElspethPumpsTheAttackerWhenItKills(t *testing.T) {
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	in := elspethPumpBoard(t, 5, bear, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != elspethPumpRow {
		t.Errorf("the heuristic chose %q, want the +3/+3 flier for the kill", got)
	}
	// The row as it was: no amount, so the attack it opens was worth 0.
	in = elspethPumpBoard(t, 5, bear, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == elspethPumpRow {
		t.Error("with no Pump declared the heuristic pumped too; the test no longer shows the difference")
	}
}

// A creature that can't attack this turn gains nothing from the pump, so
// Elspeth makes a Soldier.
func TestElspethMakesASoldierWithNoAttackToPump(t *testing.T) {
	bear := creature(cardID(2), 0, "Bear", 2, 2, func(c *protocol.CardView) { c.SummoningSick = true })
	in := elspethPumpBoard(t, 5, bear, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != elspethSoldierRow {
		t.Errorf("the heuristic chose %q, want the Soldier: the Bear can't attack", got)
	}
}
