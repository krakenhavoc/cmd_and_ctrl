package testsg

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gunk_slug_test.go — S82 seam S8-36 (#6479): Gunk Slug's three Gunk token
// cards, defined by its own reminder text, land in the target opponent's
// library; a Gunk can be cycled for {4} and can't be cast.

const gunkSlugOracle = "638cb447-6648-4697-86b3-65a3f51ca95d"

func TestGunkSlugShufflesThreeGunkIntoTheTargetOpponentsLibrary(t *testing.T) {
	spec, ok := effects.Lookup(gunkSlugOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	if effects.SelfDefinedTokens[effects.GunkName] == "" {
		t.Fatal("Gunk is not recorded as a token its defining card describes")
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	before := opp.Library.Size()
	effectstest.CastCatalogSpell(t, g, "Gunk Slug", "Creature — Slug", gunkSlugOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Library.Size() - before; got != 3 {
		t.Fatalf("the opponent's library grew by %d, want 3", got)
	}
	var gunk []uuid.UUID
	for _, c := range opp.Library.Cards {
		if c.Name == effects.GunkName {
			gunk = append(gunk, c.InstanceID)
			if !c.TokenCard || c.ManaCost != "" || len(c.Colors) != 0 || c.TypeLine != "Sorcery" || c.Owner != opp.ID {
				t.Errorf("a Gunk is %+v", c)
			}
		}
	}
	if len(gunk) != 3 {
		t.Fatalf("%d Gunk in the library, want 3", len(gunk))
	}

	// Move one Gunk to my hand to play with it.
	g.WithWriteLock(func() {
		c, _ := opp.Library.Remove(gunk[0])
		c.Owner, c.Controller = me.ID, me.ID
		me.Hand.PushTop(c)
	})
	if err := g.CastSpell(me.ID, gunk[0], game.CastSpellParams{Strict: true}); !errors.Is(err, game.ErrNoManaCost) {
		t.Errorf("casting a Gunk: err = %v, want ErrNoManaCost", err)
	}
	hand := effectstest.HandSize(me)
	effectstest.FillPool(me, 4)
	if err := g.ActivateCatalogAbility(me.ID, gunk[0], 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("cycling a Gunk: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandSize(me); got != hand {
		t.Errorf("after cycling the hand is %d, want %d (Gunk out, a card in)", got, hand)
	}
}
