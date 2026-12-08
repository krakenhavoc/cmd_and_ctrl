package legal_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// cast_as_test.go — S82 GAP8 seam S8-25 (#6479): the declaration rows of a
// cast as another card (game/cast_as.go) are enumerated exactly where the
// engine accepts them, and the dispatcher takes them.

type castAsTestPool struct{ cards []game.Card }

func (p castAsTestPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p castAsTestPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func TestCastAsDeclarationIsEnumeratedAndDispatched(t *testing.T) {
	const source = "legal-s825-form"
	prevPool, prevCastAs := game.CatalogCardPool, game.CatalogCastAs
	game.CatalogCardPool = castAsTestPool{cards: []game.Card{{OracleID: "legal-s825-mulldrifter", Name: "Mulldrifter", TypeLine: "Creature — Elemental", ManaCost: "{4}{U}"}}}
	game.CatalogCastAs = func(key string) []game.CastAsPermission {
		if key != source {
			return nil
		}
		return []game.CastAsPermission{{Label: "Cast as Mulldrifter", Who: game.CastAsYou, To: game.CastAsNamedCard,
			Card: "legal-s825-mulldrifter", CardType: "creature", FromHand: true}}
	}
	t.Cleanup(func() { game.CatalogCardPool, game.CatalogCastAs = prevPool, prevCastAs })

	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	giant := handCard(active, game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", ManaCost: "{3}{R}"})
	shock := handCard(active, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}"})
	advanceTo(t, g, game.StepPrecombatMain)

	if acts := specialActionsOf(legal.EnumerateFor(g, active.ID), giant); len(acts) != 0 {
		t.Fatalf("no permission in force: want no declaration, got %v", labels(acts))
	}
	battlefieldCard(g, active, game.Card{Name: "Form", TypeLine: "Enchantment", OracleID: source})
	moves := legal.EnumerateFor(g, active.ID)
	acts := specialActionsOf(moves, giant)
	if len(acts) != 1 || !strings.HasPrefix(acts[0].Label, "Cast as Mulldrifter") {
		t.Fatalf("want one Cast as Mulldrifter move on the creature card, got %v", labels(acts))
	}
	if acts := specialActionsOf(moves, shock); len(acts) != 0 {
		t.Errorf("a noncreature card is offered %v", labels(acts))
	}
	dispatchAll(t, g, active.ID, acts)
}
