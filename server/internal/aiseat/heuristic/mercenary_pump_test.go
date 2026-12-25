package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mercenary_pump_test.go pins #7966: the OTJ Mercenary token's "{T}:
// Target creature you control gets +1/+0 until end of turn. Activate only
// as a sorcery." declares its target entry, so the pump is priced by the
// attack it adds (temporary_effect.go) and not at a flat activation price.
// A Mercenary doesn't tap to pump itself (its own {T} takes it out of the
// attack) or a summoning-sick creature that can't attack.

const mercenaryLabel = "{T}: Target creature you control gets +1/+0 until end of turn. Activate only as a sorcery."

func mercenaryToken(id string) protocol.CardView {
	return creature(id, 0, "Mercenary", 1, 1, func(c *protocol.CardView) {
		c.IsToken = true
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: mercenaryLabel, TapCost: true, SorcerySpeed: true,
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{
				{Slot: 0, UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Power: 1}},
			}},
		}}
	})
}

// mercenaryInput is the bot's precombat main phase with a Mercenary and
// the creatures given, one activation per pick plus a pass.
func mercenaryInput(t *testing.T, merc protocol.CardView, picks ...protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{merc}, picks...)...),
		withTurn(6, 0, "precombat_main"))
	moves := []legal.Move{passMove(0)}
	moves = append(moves, activate(t, 0, merc.InstanceID, "Mercenary pumps itself", map[string]any{"targets": []map[string]string{cardTarget(merc.InstanceID)}}))
	for _, c := range picks {
		moves = append(moves, activate(t, 0, merc.InstanceID, "Mercenary pumps "+c.Name, map[string]any{"targets": []map[string]string{cardTarget(c.InstanceID)}}))
	}
	return input(0, v, moves...)
}

func TestAMercenaryDoesNotPumpItselfOrASummoningSickCreature(t *testing.T) {
	merc := mercenaryToken(cardID(1))
	sword := creature(cardID(2), 0, "Angelic Sell-Sword", 4, 4, func(c *protocol.CardView) { c.SummoningSick = true })
	in := mercenaryInput(t, merc, sword)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want a pass: neither pump adds an attack", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceTemporaryEffects = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Pass priority" {
		t.Error("with PriceTemporaryEffects off the heuristic passed too; the test no longer shows the difference")
	}
}
