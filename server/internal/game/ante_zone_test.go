package game

import (
	"testing"

	"github.com/google/uuid"
)

// ante_zone_test.go — "target card in the ante" (Darkpact, S82 seam
// ante-target-card, #5458). CR 400.1: "Some older cards also use the
// ante zone." C2 never plays for ante (owner decision #5724, CR 407.1),
// so a clause over ZoneAnte finds no zone and admits no card: the legal
// set is empty and the announce check refuses every ref (CR 601.2c).

func anteSpec() *TargetSpec {
	return &TargetSpec{Mode: "card_in_ante", Label: "target card in the ante", Zones: []ZoneKind{ZoneAnte}, Min: 1, Max: 1}
}

// The ante clause has no candidate even with a card in every other zone,
// and no game has an ante zone to look in.
func TestAnteClauseHasNoLegalTarget(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	src := pushScopedTestCreature(g, me, 0, 0)
	onField := pushScopedTestCreature(g, opp, 0, 0)
	exiled := pushExiled(g, opp, PermissionCardRef{}, false)
	inYard := uuid.New()
	g.Seats[1].Graveyard.PushTop(Card{InstanceID: inYard, Name: "Grave Bear", TypeLine: "Creature -- Bear", Owner: opp, Controller: opp})

	var zones []*Zone
	g.ReadSnapshot(func() { zones = g.zonesOfKindLocked(ZoneAnte) })
	if len(zones) != 0 {
		t.Fatalf("zonesOfKindLocked(ZoneAnte) = %d zones, want none", len(zones))
	}
	if got := legalIDs(g, sourceOf(g, me, src), anteSpec()); len(got) != 0 {
		t.Errorf("the ante clause offered %v, want nothing", got)
	}
	// CR 601.2c: an announce naming a card in some other zone is refused.
	for _, id := range []uuid.UUID{onField, exiled, inYard} {
		if legalIn(g, sourceOf(g, me, src), anteSpec(), id) {
			t.Errorf("the ante clause accepted %v, which is not in the ante", id)
		}
	}
}
