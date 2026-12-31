package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ward_once_per_spell_test.go is #9959: a permanent becomes the target of
// one spell once, however many of its instances of the word "target" name
// it (CR 601.2c), so its ward, "whenever this permanent becomes the
// target of a spell or ability" (CR 702.21a), triggers once for that
// spell (CR 603.2c). Seed 12110300
// round 8 had an Eldrazi Confluence copy with three +3/-3 modes at Ulamog's
// Dreadsire queue three ward sacrifices.

const (
	wardOnceDreadsireOracle  = "2afefaab-c614-4fca-afba-d8d206d9a8b9" // Ulamog's Dreadsire
	wardOnceConfluenceOracle = "01160cb5-6d83-4317-9522-74083b3a83bb" // Eldrazi Confluence
)

// wardItemsFrom counts the ward triggers from `src`, pending or on the stack.
func wardItemsFrom(g *game.Game, src uuid.UUID) int {
	n := effectstest.TriggersOnStackFrom(g, src)
	for _, it := range g.PendingTriggers {
		if it != nil && it.SourceCardID == src {
			n++
		}
	}
	return n
}

func TestASpellNamingOneWardedPermanentThreeTimesTriggersItsWardOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := effectstest.M3cb1Opponent(g)
	sire := effectstest.PushCatalogPermanent(g, opp.ID, "Ulamog's Dreadsire", "Creature — Eldrazi", wardOnceDreadsireOracle, false)
	effectstest.CastModal(t, g, "Eldrazi Confluence", "Instant", wardOnceConfluenceOracle,
		[]int{0, 0, 0}, []game.TargetRef{
			effectstest.ModeRef(game.TargetCard, sire, 0, 0),
			effectstest.ModeRef(game.TargetCard, sire, 1, 0),
			effectstest.ModeRef(game.TargetCard, sire, 2, 0),
		})
	if n := wardItemsFrom(g, sire); n != 1 {
		t.Fatalf("%d ward triggers from the Dreadsire, want 1 for one spell", n)
	}
}

// Two different warded permanents are two objects becoming targets: one
// ward trigger each.
func TestASpellNamingTwoWardedPermanentsTriggersEachWard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := effectstest.M3cb1Opponent(g)
	a := effectstest.PushCatalogPermanent(g, opp.ID, "Ulamog's Dreadsire", "Creature — Eldrazi", wardOnceDreadsireOracle, false)
	b := effectstest.PushCatalogPermanent(g, opp.ID, "Ulamog's Dreadsire", "Creature — Eldrazi", wardOnceDreadsireOracle, false)
	effectstest.CastModal(t, g, "Eldrazi Confluence", "Instant", wardOnceConfluenceOracle,
		[]int{0, 0, 2}, []game.TargetRef{
			effectstest.ModeRef(game.TargetCard, a, 0, 0),
			effectstest.ModeRef(game.TargetCard, b, 1, 0),
		})
	if na, nb := wardItemsFrom(g, a), wardItemsFrom(g, b); na != 1 || nb != 1 {
		t.Fatalf("ward triggers %d and %d, want 1 from each Dreadsire", na, nb)
	}
}
