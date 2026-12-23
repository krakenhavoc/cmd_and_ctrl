package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_yield_test.go is #7204's Config.CounterReadsYield
// (counter_threat.go, opposing_yield.go's yieldFor; ADR 0243).

func sphinx(controller int) protocol.CardView {
	c := creature(cardID(40), controller, "Consecrated Sphinx", 4, 6, keywords("flying"))
	c.ManaCost = "{4}{U}{U}"
	c.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Draw two cards",
		Purpose: &protocol.PurposeView{Fires: "opponent_draw", Draws: 2},
	}}
	return c
}

// sphinxWindow is 170015 A, turn 5: an opponent's Doom Blade at the bot's
// Consecrated Sphinx, with Force of Negation free by exiling Divination.
func sphinxWindow(t *testing.T, target protocol.CardView) aiseat.Input {
	t.Helper()
	blade := spell(cardID(30), 2, "Doom Blade", "{1}{B}")
	in := threatTable(t, blade, []protocol.TargetRefView{{Kind: "card", ID: target.InstanceID}}, target)
	force := spell(cardID(2), 0, "Force of Negation", "{1}{U}{U}")
	divination := spell(cardID(4), 0, "Divination", "{2}{U}")
	divination.TypeLine = "Sorcery"
	divination.Purpose = &protocol.PurposeView{Draws: 2}
	in.View.Seats[0].Hand.Cards = []protocol.CardView{force, divination}
	in.View.Seats[0].Hand.Count = 2
	in.Moves = []legal.Move{passMove(0), {
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Force (exiling Divination)", Source: uuid.MustParse(force.InstanceID),
		Params: mustJSON(t, map[string]any{
			"instance_id": force.InstanceID, "from_zone": "hand", "alternative_cost": "pitch",
			"alt_cost_ids": []string{divination.InstanceID}, "targets": []map[string]string{cardTarget(blade.InstanceID)},
		}),
	}}
	return in
}

func TestForceOfNegationSavesConsecratedSphinx(t *testing.T) {
	// Just cast, so still summoning-sick.
	cast := sphinx(0)
	cast.SummoningSick = true
	in := sphinxWindow(t, cast)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Force (exiling Divination)" {
		t.Errorf("the heuristic chose %q, want the pitch to save the Sphinx", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.CounterReadsYield = false })
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Errorf("switch off: the heuristic chose %q, want a pass; the test shows nothing", got)
	}
	// The same body without the row is not worth two cards.
	vanilla := cast
	vanilla.AbilityRows = nil
	in = sphinxWindow(t, vanilla)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("a vanilla 4/6 flier: the heuristic chose %q, want a pass", got)
	}
}

// The Sphinx an opponent casts is countered for more than its body, and
// the one it controls is a better removal target.
func TestAnOpposingSphinxIsPricedByItsDraws(t *testing.T) {
	cast := sphinx(1)
	in := threatTable(t, cast, nil)
	off := withConfig(func(c *heuristic.Config) { c.CounterReadsYield = false })
	if on, was := rankValue(t, heuristic.New(), in, "Counter it"), rankValue(t, off, in, "Counter it"); on <= was {
		t.Errorf("countering an opponent's Sphinx priced %.2f with the switch on and %.2f off, want more", on, was)
	}
}
