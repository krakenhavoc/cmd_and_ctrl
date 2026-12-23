package aiseat_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// impulse_pick_test.go — #7294. Config.ImpulsePickPlayable keys on the
// "(you may play it this turn)" in the question of Florian, Voldaren
// Scion's look, because the heuristic cannot import game. This test
// drives the real trigger and fails if that wording drifts.
func TestFlorianQuestionCarriesTheImpulseMarker(t *testing.T) {
	g := newSettledTable(t, 11)
	seat := g.Seats[0]
	florian := game.Card{InstanceID: uuid.New(), Name: "Florian, Voldaren Scion", TypeLine: "Legendary Creature — Vampire Noble",
		ManaCost: "{1}{B}{R}", Power: 3, Toughness: 3, Owner: seat.ID, Controller: seat.ID}
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(florian)
		opp := g.Seats[1].ID
		if g.TurnTally.Players == nil {
			g.TurnTally.Players = map[uuid.UUID]game.PlayerTurnTally{}
		}
		tally := g.TurnTally.Players[opp]
		tally.LifeLost = 2
		g.TurnTally.Players[opp] = tally
		item := &game.StackItem{Controller: seat.ID, SourceCardID: florian.InstanceID}
		if err := effects.Cmdr2B09FlorianLook(g, item); err != nil {
			t.Fatalf("Florian's look: %v", err)
		}
	})
	if !owesChoice(g, seat.ID) {
		t.Fatal("Florian asked nothing; the test no longer reaches the pick")
	}
	var reason string
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Chooser == seat.ID {
				reason = c.Reason
			}
		}
	})
	if !strings.Contains(reason, heuristic.ImpulsePickMarker) {
		t.Fatalf("Florian asks %q, which no longer contains heuristic.ImpulsePickMarker %q: "+
			"Config.ImpulsePickPlayable would stop matching it", reason, heuristic.ImpulsePickMarker)
	}
	if took := driveChoices(t, g, heuristic.New(), seat.ID, 4); len(took) != 1 {
		t.Fatalf("took %v, want one pick", took)
	}
}
