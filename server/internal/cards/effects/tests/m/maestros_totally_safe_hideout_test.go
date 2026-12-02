package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const hideoutOracle = "98b264d6-897b-49d9-82c4-ce82610fa62e"

func TestMaestrosHideoutIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(hideoutOracle)
	if !ok {
		t.Fatal("Maestros' Totally Safe Hideout is not registered")
	}
	if spec.Name != "Maestros' Totally Safe Hideout" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// playHideout plays the land from my hand as my land drop.
func playHideout(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Maestros' Totally Safe Hideout", TypeLine: "Land",
			OracleID: hideoutOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("play the land: %v", err)
	}
	return id
}

func hideoutsOnBattlefield(g *game.Game, me uuid.UUID) (cards []game.Card) {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == "Maestros' Totally Safe Hideout" && c.Controller == me {
			cards = append(cards, c)
		}
	}
	return cards
}

// Land casualty 2: sacrificing a power-2 creature as it enters makes a
// token copy of the land; both enter tapped.
func TestMaestrosHideoutLandCasualtyCopiesTheLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Rat", 1, 1)
	playHideout(t, g, me)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("no land casualty prompt")
	}
	for _, id := range c.DiscardOptions {
		if id == small {
			t.Error("a power-1 creature was offered")
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	if effects.OnBattlefield(g, bear) {
		t.Fatal("the creature was not sacrificed")
	}
	hs := hideoutsOnBattlefield(g, me.ID)
	if len(hs) != 2 {
		t.Fatalf("%d Hideouts, want the land and a token copy", len(hs))
	}
	tokens := 0
	for _, h := range hs {
		if h.IsToken() {
			tokens++
		}
		if !h.Tapped {
			t.Errorf("%s (token %v) entered untapped", h.Name, h.IsToken())
		}
	}
	if tokens != 1 {
		t.Errorf("%d tokens, want 1", tokens)
	}
	if effectstest.LatestChooseCardsFor(g, me.ID) != nil {
		t.Error("the token asked again with no power-2 creature left")
	}
}

// The token copy has land casualty too: with a second big creature, its own
// entry asks again.
func TestMaestrosHideoutTokenCopyAsksAgain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 3, 3)
	playHideout(t, g, me)
	effectstest.AnswerChooseCards(t, g, me.ID, a)
	if effectstest.LatestChooseCardsFor(g, me.ID) == nil {
		t.Fatal("the token copy did not ask")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, b)
	if n := len(hideoutsOnBattlefield(g, me.ID)); n != 3 {
		t.Errorf("%d Hideouts, want 3", n)
	}
}

// Declined: no sacrifice and no token.
func TestMaestrosHideoutDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	playHideout(t, g, me)
	effectstest.AnswerChooseCards(t, g, me.ID)
	if !effects.OnBattlefield(g, bear) || len(hideoutsOnBattlefield(g, me.ID)) != 1 {
		t.Error("declining sacrificed or copied")
	}
}
