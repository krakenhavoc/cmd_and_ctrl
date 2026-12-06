package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestF269OrganHarvestSacrificesAndAddsBB(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "C", "Creature — Bear", 2, 2)
	effectstest.B12PlayFromHand(t, g, "Organ Harvest", "Sorcery", "d0180a42-b7eb-4ea2-9f13-e6cf573f8004", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if prompt == nil {
		t.Fatalf("no sacrifice prompt: %+v", g.PendingChoices)
	}
	if prompt.ChooseMin != 0 || prompt.ChooseMax != 3 {
		t.Errorf("bounds %d..%d, want any number of 3", prompt.ChooseMin, prompt.ChooseMax)
	}
	if err := g.ResolveOwnPermanents(prompt.ID, me.ID, []uuid.UUID{a, b}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(c) {
		t.Error("exactly the two chosen creatures should be sacrificed")
	}
	if got := me.ManaPool.Total(); got != 4 {
		t.Errorf("mana pool %d, want 4 ({B}{B} twice)", got)
	}
}

func TestF269GetALifeChangesNobodysLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { me.Life = 17; opp.Life = 5 })
	effectstest.CastCatalogSpell(t, g, "Get a Life", "Instant", "2698465c-5171-4710-acb0-4aaceccfcc18", []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 17 || opp.Life != 5 {
		t.Errorf("life %d / %d, want 17 / 5: a lone player has no teammates to exchange with", me.Life, opp.Life)
	}
}
