package aiseat_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chosen_type_harm_bot_test.go — #7757. The heuristic seat casting
// Extinction with no Elves of its own names the opponent's Elves, not its
// own Goblin: legal offers the opponents' tribes ranked by the value they
// would remove less the bot's own (harmedCreatureTypeAnswers), and the
// seat takes the best-ranked answer.
func TestHeuristicExtinctionNamesTheOpponentsTribe(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushTribalCreature(g, me.ID, "Goblin Guide", "Creature — Goblin Scout", 2, 2)
	effectstest.PushTribalCreature(g, opp.ID, "Llanowar Elves", "Creature — Elf", 1, 1)
	effectstest.PushTribalCreature(g, opp.ID, "Elvish Mystic", "Creature — Elf", 1, 1)
	effectstest.CastAndPause(t, g, "Extinction", "Sorcery", "f3f01fe8-0a2c-4afa-94d2-268d27c0d252")

	moves := legal.EnumerateFor(g, me.ID)
	d, err := heuristic.New().Decide(context.Background(), aiseat.Input{
		View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves,
	})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Index < 0 || d.Index >= len(moves) {
		t.Fatalf("decision %d out of %d moves", d.Index, len(moves))
	}
	if got := moves[d.Index].Label; got != "Extinction — choose a creature type: Elf" {
		t.Fatalf("the bot answered %q, want Elf (offered %v)", got, harmTypeLabels(moves))
	}
	c := effectstest.PendingOfKind(g, game.PendingChoiceCreatureType)
	if c == nil || c.Chooser != me.ID {
		t.Fatal("the prompt is not the bot's")
	}
}

func harmTypeLabels(moves []legal.Move) []string {
	out := make([]string, len(moves))
	for i, m := range moves {
		out[i] = m.Label
	}
	return out
}
