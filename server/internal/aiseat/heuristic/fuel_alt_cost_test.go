package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fuel_alt_cost_test.go is #7204's Config.FuelReadsAltCosts (fuel.go).

// 170015 A, turn 5: Force of Negation was offered pitching Cyclonic Rift
// (+6.12) or Divination (+4.92), and the Rift was priced by its
// single-target bounce. Held for its overload, a one-sided sweep of the
// opponents' boards, it is the card to keep: the pitch takes Divination.
func TestForceOfNegationPitchesDivinationNotTheRift(t *testing.T) {
	threat := creature(cardID(30), 1, "Big Dragon", 7, 7, keywords("flying"))
	threat.ManaCost = "{5}{R}{R}"
	in := threatTable(t, threat, nil, bigArmy(1, 3, 200)...)
	force := spell(cardID(2), 0, "Force of Negation", "{1}{U}{U}")
	rift := spell(cardID(3), 0, "Cyclonic Rift", "{1}{U}")
	rift.AlternativeCosts = []protocol.AlternativeCostView{{
		Key: "overload", ManaCost: "{6}{U}",
		Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "nonland_permanents", How: "bounce", OpponentsOnly: true}},
	}}
	divination := spell(cardID(4), 0, "Divination", "{2}{U}")
	divination.TypeLine = "Sorcery"
	divination.Purpose = &protocol.PurposeView{Draws: 2}
	in.View.Seats[0].Hand.Cards = []protocol.CardView{force, rift, divination}
	in.View.Seats[0].Hand.Count = 3
	pitch := func(label, id string) legal.Move {
		return legal.Move{
			Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: label, Source: uuid.MustParse(force.InstanceID),
			Params: mustJSON(t, map[string]any{
				"instance_id": force.InstanceID, "from_zone": "hand", "alternative_cost": "pitch",
				"alt_cost_ids": []string{id}, "targets": []map[string]string{cardTarget(threat.InstanceID)},
			}),
		}
	}
	in.Moves = []legal.Move{passMove(0), pitch("Force (exiling Cyclonic Rift)", rift.InstanceID), pitch("Force (exiling Divination)", divination.InstanceID)}
	off := withConfig(func(c *heuristic.Config) { c.FuelReadsAltCosts = false })
	on, offRift := rankValue(t, heuristic.New(), in, "Force (exiling Cyclonic Rift)"), rankValue(t, off, in, "Force (exiling Cyclonic Rift)")
	if on >= offRift {
		t.Errorf("the Rift pitch priced %.2f with the switch on and %.2f off, want the overload to make the Rift dearer", on, offRift)
	}
	if offDiv := rankValue(t, off, in, "Force (exiling Divination)"); offRift <= offDiv {
		t.Fatalf("switch off: the Rift pitch %.2f is no better than Divination's %.2f; the test shows nothing", offRift, offDiv)
	}
	if div := rankValue(t, heuristic.New(), in, "Force (exiling Divination)"); on >= div {
		t.Errorf("the Rift pitch priced %.2f, Divination's %.2f: want Divination pitched", on, div)
	}
}
