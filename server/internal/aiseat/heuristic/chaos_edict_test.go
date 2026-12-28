package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chaos_edict_test.go is Config.PriceChaosEdicts (chaos_edict.go, #8337):
// The Pit's chaos, "each player sacrifices a nonartifact creature".

// thePit is The Pit as the wire carries it: its chaos row an edict with no
// target, marked chaos.
func thePit() protocol.CardView {
	remove := []string{"remove"}
	return protocol.CardView{InstanceID: cardID(63), Name: "The Pit", TypeLine: "Plane — The Abyss",
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Each player creates their choice of a 3/3 white Angel or a 6/6 black Demon token"},
			{Kind: "triggered", Label: "Each player sacrifices a nonartifact creature", Chaos: true,
				Purpose: &protocol.PurposeView{Answers: &remove}},
		}}
}

func withoutChaosEdicts() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceChaosEdicts = false })
}

// The bot's two big creatures alone on the table: a chaos takes one of
// them and nothing from anyone else, so the free roll is skipped. Off, the
// row is unread and the bot rolls.
func TestChaosEdictSkipsTheRollThatTakesOnlyTheBotsCreature(t *testing.T) {
	mine := []protocol.CardView{creature(cardID(1), 0, "Dragon", 6, 6), creature(cardID(2), 0, "Dragon", 6, 6)}
	in := freeDieTable(t, thePit(), nil, mine)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("chose %q, want the pass: the chaos sacrifices only the bot's Dragon", got)
	}
	if got := chose(t, in, decide(t, withoutChaosEdicts(), in)); got != "Roll the planar die {0}" {
		t.Fatalf("PriceChaosEdicts off chose %q; the test no longer shows the difference", got)
	}
}

// An artifact creature is not a nonartifact creature: with only an
// artifact Dragon, the chaos takes nothing from the bot and the roll is
// taken. And with an opponent's creature beside the bot's, the edict
// costs both and the roll stays.
func TestChaosEdictKeepsTheRollOtherwise(t *testing.T) {
	art := creature(cardID(1), 0, "Steel Dragon", 6, 6)
	art.TypeLine = "Artifact Creature — Dragon"
	for _, tc := range []struct {
		name  string
		board []protocol.CardView
	}{
		{"only an artifact creature", []protocol.CardView{art}},
		{"only an opponent's creatures", []protocol.CardView{creature(cardID(2), 1, "Dragon", 6, 6)}},
		{"one each", []protocol.CardView{creature(cardID(1), 0, "Dragon", 6, 6), creature(cardID(2), 1, "Dragon", 6, 6)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := freeDieTable(t, thePit(), nil, tc.board)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Roll the planar die {0}" {
				t.Fatalf("chose %q, want the free roll", got)
			}
		})
	}
}
