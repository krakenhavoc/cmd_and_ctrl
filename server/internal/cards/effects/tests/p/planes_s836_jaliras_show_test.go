package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_s836_jaliras_show_test.go — S82 seam S8-36 (#6479): Jalira's Show's
// self-defined Performer on each attack, and its destroy with a reflexive
// reveal, on a Planechase table.

var s836Jalira = effectstest.PlaneFixture{Oracle: "eea700a1-a5f5-4b9e-aa03-8e092deb7396", Name: "Jalira's Show", TypeLine: "Plane — Las Vegas"}

func TestS836JalirasShowIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s836Jalira)
	if effects.SelfDefinedTokens["1/1 red Performer with flying"] != s836Jalira.Oracle {
		t.Error("the Performer is not recorded as defined by Jalira's Show")
	}
}

func TestS836JalirasShowMakesOnePerformerPerAttack(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s836Jalira)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	f196Settle(t, g, me.ID, uuid.Nil, false)
	performers := s702Tokens(g, me.ID, "Performer")
	if len(performers) != 1 {
		t.Fatalf("%d Performers after one attack with two creatures, want 1", len(performers))
	}
	id := performers[0].InstanceID
	if p, tough := effectstest.PtOf(t, g, id); p != 1 || tough != 1 || !effectstest.HasEffectiveKeyword(t, g, id, "flying") ||
		!performers[0].HasColor("R") || !performers[0].HasSubtype("Performer") {
		t.Errorf("the Performer is %d/%d %+v", p, tough, performers[0])
	}
}

func TestS836JalirasShowDestroysThenTheControllerRevealsForACreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s836Jalira)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	creature := f196Top(opp, "Replacement", "Creature — Wolf", "{2}{G}")
	f196Top(opp, "Spell", "Sorcery", "{1}")
	libs := opp.Library.Size()
	rollChaos(t, g, me.ID)
	f196Settle(t, g, me.ID, victim, false)
	if effects.OnBattlefield(g, victim) {
		t.Error("the target survived")
	}
	c, ok := effectstest.LookupBattlefield(g, creature)
	if !ok || c.Controller != opp.ID {
		t.Fatalf("the opponent's next creature card did not enter under their control (%v)", ok)
	}
	if opp.Library.Size() != libs-1 {
		t.Errorf("library %d (was %d), want one fewer", opp.Library.Size(), libs)
	}
}

func TestS836JalirasShowRevealsNothingWhenNothingWasDestroyed(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s836Jalira)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, victim); c != nil {
			c.Keywords = append(c.Keywords, "indestructible")
		}
	})
	creature := f196Top(opp, "Replacement", "Creature — Wolf", "{2}{G}")
	libs := opp.Library.Size()
	rollChaos(t, g, me.ID)
	f196Settle(t, g, me.ID, victim, false)
	if !effects.OnBattlefield(g, victim) {
		t.Fatal("an indestructible creature was destroyed")
	}
	if _, ok := effectstest.LookupBattlefield(g, creature); ok || opp.Library.Size() != libs {
		t.Error("the controller revealed although nothing was destroyed")
	}
	_ = game.ZoneLibrary
}
