package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// sin_unending_cataclysm_team_test.go — #9981: at a team table Sin's
// suggested pick reads a teammate's permanents as the caster's own (CR
// 102.3), so it leaves a teammate's +1/+1 counters alone and still takes
// a teammate's -1/-1 counters and an opponent's counters.
func TestSinSuggestionKeepsATeammatesCountersAtAnEmperorTable(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var mate, foe *game.Player
	for _, p := range g.Seats {
		switch {
		case mate == nil && g.AreTeammates(me.ID, p.ID):
			mate = p
		case foe == nil && g.IsOpponent(me.ID, p.ID) && g.WithinInfluenceLocked(me.ID, p.ID):
			foe = p
		}
	}
	if mate == nil || foe == nil {
		t.Fatal("no teammate, or no opponent within range")
	}
	mateGrown := effectstest.B12Creature(g, mate.ID, "Teammate's Hydra", "Creature — Hydra", 0, 0)
	effectstest.AddCounters(t, g, mateGrown, game.CounterPlusOne, 3)
	mateWithered := effectstest.B12Creature(g, mate.ID, "Teammate's Withered Bear", "Creature — Bear", 3, 3)
	effectstest.AddCounters(t, g, mateWithered, game.CounterMinusOne, 1)
	theirs := effectstest.B12Creature(g, foe.ID, "Their Hydra", "Creature — Hydra", 0, 0)
	effectstest.AddCounters(t, g, theirs, game.CounterPlusOne, 2)

	castSin(t, g)
	c := effectstest.EntryChoiceOfKind(g, game.PendingChoiceEntryChoosePermanents, me.ID)
	if c == nil {
		t.Fatal("Sin did not ask")
	}
	suggested := map[uuid.UUID]bool{}
	for _, s := range c.ChooseSuggested {
		suggested[s] = true
	}
	if suggested[mateGrown] {
		t.Error("the suggestion strips a teammate's +1/+1 counters")
	}
	if !suggested[mateWithered] || !suggested[theirs] {
		t.Errorf("suggested %v: want the teammate's -1/-1 creature and the opponent's creature", c.ChooseSuggested)
	}
}
