package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestAnIdleXPermanentIsChargedOnlyForItsEntersRow: at X=0 an {X}
// permanent is charged for the row the view marks as its enters row
// (AbilityRowView.Enters, #7637), never for a trigger that fires on
// something else (Config.IdleEntersReadsEntersMark, #7711). With the switch
// off the first unmarked triggered row is charged, as before.
func TestAnIdleXPermanentIsChargedOnlyForItsEntersRow(t *testing.T) {
	noCharge := earlyWithout(func(c *heuristic.Config) { c.ChargeIdleEnters = false })
	unmarked := earlyWithout(func(c *heuristic.Config) { c.IdleEntersReadsEntersMark = false })
	charge := func(p *heuristic.Policy, rows ...protocol.AbilityRowView) float64 {
		c := creature(cardID(30), 0, "Hydra", 3, 3, func(c *protocol.CardView) { c.ManaCost, c.AbilityRows = "{X}{G}{G}", rows })
		v := earlyBoard(8, []protocol.CardView{c}, swamps(4, 40))
		m := castMove(t, 0, c.InstanceID, "Cast Hydra")
		m.Params = mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand", "x_value": 0})
		moves := []legal.Move{passMove(0), m}
		return valueOf(t, noCharge, v, 1, moves...) - valueOf(t, p, v, 1, moves...)
	}
	near := func(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }
	enters := protocol.AbilityRowView{Kind: "triggered", Label: "Mill X cards", Enters: true}
	engine := protocol.AbilityRowView{Kind: "triggered", Label: "Whenever another creature you control enters, put a +1/+1 counter on it"}
	on := heuristic.New()
	none, one := charge(on), charge(on, enters)
	if one <= none+1e-9 {
		t.Fatalf("a marked enters row adds nothing to the charge: %.2f, %.2f without it", one, none)
	}
	if got := charge(on, engine); !near(got, none) {
		t.Errorf("an engine's trigger only: charged %.2f, want %.2f (no row)", got, none)
	}
	if got := charge(on, engine, enters); !near(got, one) {
		t.Errorf("an engine's trigger before the enters row: charged %.2f, want %.2f", got, one)
	}
	// The guard: with the switch off the engine's trigger is charged as the
	// enters row, as it was before the mark was read.
	if got := charge(unmarked, engine); !near(got, charge(unmarked, enters)) {
		t.Errorf("switch off, an engine's trigger only: charged %.2f, want %.2f (charged as the enters row)", got, charge(unmarked, enters))
	}
}
