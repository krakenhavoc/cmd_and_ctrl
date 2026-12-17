package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// upkeep_activation_test.go is #6700's Config.ActivationsWaitForMain:
// an activation that costs mana waits for the bot's first main phase.

func upkeepActivations() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ActivationsWaitForMain = false
	return heuristic.NewWithConfig(c)
}

// upkeepTable is the bot's own `step` with an empty stack, four lands
// and an artifact whose row costs `cost` and {T} and draws three (a
// tapping row is no mana sink, as Academy Ruins and Treasure Vault are
// not).
func upkeepTable(t *testing.T, step, cost string) aiseat.Input {
	t.Helper()
	well := protocol.CardView{
		InstanceID: cardID(1), Name: "Arcane Well", TypeLine: "Artifact", KnownByYou: true,
		Owner: seatID(0).String(), Controller: seatID(0).String(),
	}
	well.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: cost + ", {T}: Draw three cards.", ManaCost: cost, TapCost: true,
		Purpose: &protocol.PurposeView{Draws: 3}}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(2)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{well}, manaLands(4, 0, 100)...)...),
		withTurn(9, 0, step),
	)
	return input(0, v, passMove(0), activate(t, 0, well.InstanceID, "Draw", nil))
}

// judged-2915d823-1525-s3 (Treasure Vault) and judged-858fa79b-587-s2
// (Academy Ruins): mana spent in the bot's own upkeep is the main
// phase's. The activation waits; with the switch off it was taken.
func TestUpkeepActivationWaitsForTheMainPhase(t *testing.T) {
	for _, step := range []string{"upkeep", "draw"} {
		in := upkeepTable(t, step, "{3}")
		if got := chose(t, in, decide(t, upkeepActivations(), in)); got != "Draw" {
			t.Fatalf("%s: with ActivationsWaitForMain off the heuristic chose %q; the test needs a row it takes", step, got)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
			t.Errorf("%s: the heuristic chose %q, want to wait for the main phase", step, got)
		}
	}
	in := upkeepTable(t, "precombat_main", "{3}")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Draw" {
		t.Errorf("in the main phase the heuristic chose %q, want the activation", got)
	}
}
