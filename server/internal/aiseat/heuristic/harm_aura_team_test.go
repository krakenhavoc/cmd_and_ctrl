package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// harm_aura_team_test.go pins #10136's Config.HarmAuraSparesTeammate: a
// neutralising Aura (Kenrith's Transformation, which now declares its
// harm) never goes on the teammate's creature at Two-Headed Giant, and
// at an opponent's creature it is removal.

func noHarmAuraSparesTeammate(c *heuristic.Config) { c.HarmAuraSparesTeammate = false }

// kenrithBoard is seed 16710501's turn 2 (seq 103) in small: the bot is
// seat 0 with two Forests and Kenrith's Transformation; its teammate,
// seat 1, has Birds of Paradise and a tapped Llanowar Elves; the other
// team has no creature unless opp is set.
func kenrithBoard(t *testing.T, opp bool) aiseat.Input {
	t.Helper()
	kt := spell(cardID(1), 0, "Kenrith's Transformation", "{1}{G}")
	kt.TypeLine = "Enchantment — Aura"
	kt.Purpose = &protocol.PurposeView{Aura: "harm"}
	birds := creature(cardID(10), 1, "Birds of Paradise", 0, 1, keywords("flying"))
	elves := creature(cardID(11), 1, "Llanowar Elves", 1, 1, tapped())
	bf := append(forests(2, 40), birds, elves)
	hosts := []protocol.CardView{birds, elves}
	if opp {
		angel := creature(cardID(20), 2, "Serra Angel", 4, 4, keywords("flying", "vigilance"))
		bf = append(bf, angel)
		hosts = append(hosts, angel)
	}
	seats := teamSeats(30, 30)
	seats[0].Hand.Cards = []protocol.CardView{kt}
	v := newView(seats, withBattlefield(bf...), withTurn(2, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0)}
	for _, h := range hosts {
		m := castMove(t, 0, kt.InstanceID, "Cast Kenrith's Transformation targeting "+h.Name)
		m.Params = mustJSON(t, map[string]any{"instance_id": kt.InstanceID, "from_zone": "hand",
			"targets": []map[string]string{cardTarget(h.InstanceID)}})
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

// Seed 16710501: the Aura went on the teammate's Birds at +1.50 with no
// opposing creature in play. Passing keeps it.
func TestAHarmAuraNeverGoesOnTheTeammate(t *testing.T) {
	in := kenrithBoard(t, false)
	const birds = "Cast Kenrith's Transformation targeting Birds of Paradise"
	on := rankValue(t, heuristic.New(), in, birds)
	off := rankValue(t, withConfig(noHarmAuraSparesTeammate), in, birds)
	if on >= 0 {
		t.Errorf("the Aura on the teammate's Birds at %.2f, want below passing", on)
	}
	if off <= 0 {
		t.Errorf("with the switch off the Aura on the teammate's Birds at %.2f, want the old price above passing", off)
	}
	if got := in.Moves[decide(t, heuristic.New(), in).Index].Label; got != "Pass priority" && got != in.Moves[0].Label {
		t.Errorf("the heuristic chose %q, want a pass", got)
	}
}

// At an opponent's creature it is removal, and the switch changes nothing.
func TestAHarmAuraGoesOnTheOtherTeam(t *testing.T) {
	in := kenrithBoard(t, true)
	const angel = "Cast Kenrith's Transformation targeting Serra Angel"
	if got := in.Moves[decide(t, heuristic.New(), in).Index].Label; got != angel {
		t.Errorf("the heuristic chose %q, want %q", got, angel)
	}
	if on, off := rankValue(t, heuristic.New(), in, angel), rankValue(t, withConfig(noHarmAuraSparesTeammate), in, angel); on != off || on <= 0 {
		t.Errorf("at the Angel %.3f with the switch, %.3f without; want the same, above passing", on, off)
	}
}

func TestHarmAuraSparesTeammateSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().HarmAuraSparesTeammate || heuristic.BaselineConfig().HarmAuraSparesTeammate {
		t.Error("want HarmAuraSparesTeammate on in DefaultConfig and off in BaselineConfig")
	}
}
