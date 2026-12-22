package aiseat_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hideaway_pick_test.go — #7147. A hideaway's face-down exile hides the
// card its permanent later plays for free, so the heuristic must hide the
// spell, not the land. The heuristic cannot import game, so it keys on
// the wording of effects.Hideaway's question; this test drives the real
// trigger and fails if that wording drifts from what the heuristic reads.
func TestHeuristicHidesTheSpellNotTheLand(t *testing.T) {
	g := newSettledTable(t, 11)
	seat := g.Seats[0]
	ursine := game.Card{InstanceID: uuid.New(), Name: "Evercoat Ursine", TypeLine: "Creature — Elemental Bear",
		ManaCost: "{4}{G}", Owner: seat.ID, Controller: seat.ID}
	mountain := game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: seat.ID, Controller: seat.ID}
	forest := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: seat.ID, Controller: seat.ID}
	hydra := game.Card{InstanceID: uuid.New(), Name: "Big Hydra", TypeLine: "Creature — Hydra", ManaCost: "{3}{G}{G}",
		Power: 5, Toughness: 5, Owner: seat.ID, Controller: seat.ID}
	ab := effects.Hideaway("Evercoat Ursine", 3)
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(ursine)
		seat.Library.PushTop(hydra)
		seat.Library.PushTop(forest)
		seat.Library.PushTop(mountain)
		src := g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
		item := ab.Build(game.Event{}, &src, game.Characteristic{}, g)
		if err := ab.Effect(g, item); err != nil {
			t.Fatalf("hideaway effect: %v", err)
		}
	})
	if !owesChoice(g, seat.ID) {
		t.Fatal("the hideaway asked nothing; the test no longer reaches the pick")
	}
	var reason string
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Chooser == seat.ID {
				reason = c.Reason
			}
		}
	})
	if !strings.HasSuffix(reason, heuristic.HideawayQuestionSuffix) {
		t.Fatalf("the hideaway asks %q, which no longer ends with heuristic.HideawayQuestionSuffix %q: "+
			"Config.PriceHideawayPicks would stop matching it", reason, heuristic.HideawayQuestionSuffix)
	}
	took := driveChoices(t, g, heuristic.New(), seat.ID, 4)
	if len(took) != 1 {
		t.Fatalf("took %v, want one pick", took)
	}
	for _, c := range seat.Library.Cards {
		if c.InstanceID == hydra.InstanceID {
			t.Fatalf("the Hydra is still in the library (took %q): the hideaway hid a land; "+
				"if effects.Hideaway's question changed, update HideawayQuestionSuffix", took[0])
		}
	}
}
