package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_pump_until_eot_test.go pins #7933: a trigger's change until end
// of turn on one of the bot's own creatures (Hemosymbic Mite's and Ashroot
// Animist's +X/+X) is priced by what it does this turn, through the row's
// declared entry (trigger_targets.go into temporary_effect.go), so it
// goes on the attacker rather than on a bigger creature that is not in
// combat. A lasting change (a +1/+1 counter) still goes on the bigger
// body.

// ownTriggerPick is the prompt of source's targeting trigger, whose row
// declares entry, over the bot's creatures attacker (attacking seat 1)
// and idle (summoning sick), in the declare attackers step.
func ownTriggerPick(t *testing.T, entry protocol.TargetPurposeView) aiseat.Input {
	t.Helper()
	targets := []protocol.TargetPurposeView{entry}
	src := creature(cardID(9), 0, "Hemosymbic Mite", 1, 1, func(c *protocol.CardView) {
		c.Tapped, c.AttackingTarget = true, seatID(1).String()
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Another target creature you control gets +X/+X",
			Purpose: &protocol.PurposeView{Targets: &targets}}}
	})
	loki := creature(cardID(1), 0, "Loki", 3, 3, func(c *protocol.CardView) { c.Tapped, c.AttackingTarget = true, seatID(1).String() })
	nazahn := creature(cardID(2), 0, "Nazahn", 5, 4, func(c *protocol.CardView) { c.SummoningSick = true })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(src, nazahn, loki),
		withTurn(6, 0, "declare_attackers"),
		withChoice(protocol.PendingChoiceView{
			ID: "own", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "another target creature you control",
			Source:          src.InstanceID,
			SharedTargetKey: "oracle|triggered|0|Hemosymbic Mite — another target creature you control gets +X/+X|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{nazahn.InstanceID, loki.InstanceID}},
		}))
	return input(0, v,
		choiceMove(t, 0, "own", "on Nazahn", map[string]any{"target": cardTarget(nazahn.InstanceID)}),
		choiceMove(t, 0, "own", "on Loki", map[string]any{"target": cardTarget(loki.InstanceID)}),
	)
}

func TestATriggersPumpUntilEndOfTurnGoesOnTheAttacker(t *testing.T) {
	in := ownTriggerPick(t, protocol.TargetPurposeView{Slot: 0, UntilEndOfTurn: "benefit"})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "on Loki" {
		t.Errorf("the heuristic chose %q, want the attacker", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceTemporaryEffects = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "on Nazahn" {
		t.Errorf("with PriceTemporaryEffects off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Ashroot Animist's trample with the +X/+X reads the same.
func TestATriggersTrampleUntilEndOfTurnGoesOnTheAttacker(t *testing.T) {
	in := ownTriggerPick(t, protocol.TargetPurposeView{Slot: 0, UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Keywords: []string{"trample"}}})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "on Loki" {
		t.Errorf("the heuristic chose %q, want the attacker", got)
	}
}

// Guard: a lasting +1/+1 counter is priced as before, by the body it
// grows, whether or not that creature is in combat.
func TestATriggersLastingCounterStillGoesOnTheBiggerBody(t *testing.T) {
	in := ownTriggerPick(t, protocol.TargetPurposeView{Slot: 0, Lasting: "benefit"})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "on Nazahn" {
		t.Errorf("the heuristic chose %q, want the bigger body for a lasting counter", got)
	}
}
