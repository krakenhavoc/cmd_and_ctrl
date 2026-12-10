package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsst "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/st"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// summitfest_closing_ceremony_test.go — S82 GAP9 seam S9-22 (#6479): an
// instant's trigger that watches other casts while it is on the stack.

func summitfestIntensity(g *game.Game, id uuid.UUID) int {
	var n int
	g.WithWriteLock(func() { n = g.IntensityForEffect(id) })
	return n
}

func summitfestCastFromHand(t *testing.T, g *game.Game, p *game.Player, c game.Card) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, game.CastSpellParams{Strict: true, HoldPriority: true}); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestSummitfestClosingCeremonyIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(cardsst.SummitfestClosingCeremonyOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%s caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
	if spec.StartingIntensity == nil || *spec.StartingIntensity != 3 {
		t.Errorf("starting intensity %v, want 3", spec.StartingIntensity)
	}
}

// On the stack, a five-mana instant cast after it intensifies it; a
// four-mana one does not. It then adds X {U} and X {R} and draws.
func TestSummitfestClosingCeremonyCovercastFromTheStack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{U}{U}{U}{R}{R}")
	sf := summitfestCastFromHand(t, g, me, game.Card{Name: "Summitfest Closing Ceremony", TypeLine: "Instant", ManaCost: "{3}{U}{R}", OracleID: cardsst.SummitfestClosingCeremonyOracle})
	if got := summitfestIntensity(g, sf); got != 3 {
		t.Fatalf("intensity %d on the stack, want 3", got)
	}
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}")
	summitfestCastFromHand(t, g, me, game.Card{Name: "Small Trick", TypeLine: "Instant", ManaCost: "{4}"})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	summitfestCastFromHand(t, g, me, game.Card{Name: "Big Trick", TypeLine: "Instant", ManaCost: "{5}"})
	hand := effectstest.HandSize(me)
	// Resolve the trigger, the big trick and the small trick,
	// stopping with Summitfest about to resolve.
	for i := 0; i < 40 && effectstest.StackLen(g) > 1; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if got := summitfestIntensity(g, sf); got != 4 {
		t.Fatalf("intensity %d after one five-mana instant and a four-mana one, want 4", got)
	}
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	for i := 0; i < 8 && effectstest.StackLen(g) > 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if n := me.ManaPool.Total(); n != 8 {
		t.Errorf("%d mana after Summitfest resolved, want 8 ({U} and {R} four times each)", n)
	}
	if got := effectstest.HandSize(me) - hand; got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
}

// From the hand it watches nothing.
func TestSummitfestClosingCeremonyDoesNothingFromTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Summitfest Closing Ceremony", TypeLine: "Instant", ManaCost: "{3}{U}{R}",
			OracleID: cardsst.SummitfestClosingCeremonyOracle, Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	summitfestCastFromHand(t, g, me, game.Card{Name: "Big Trick", TypeLine: "Instant", ManaCost: "{5}"})
	effectstest.PassPriorityAroundTable(t, g)
	if got := summitfestIntensity(g, id); got != 3 {
		t.Errorf("intensity %d in the hand, want 3", got)
	}
}
