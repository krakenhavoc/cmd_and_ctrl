package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const zimoneOracle = "ab9080eb-3706-41ac-8b4e-65d082e66c8d"

func TestZimoneTheCalculatingIsRegisteredFull(t *testing.T) {
	for _, id := range []string{zimoneOracle, zimoneOracle + "#1"} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v completeness=%v caveats=%v", id, ok, spec.Completeness, spec.Caveats)
		}
	}
}

func zimoneOnBattlefield(g *game.Game, me uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, effectstest.FraCard(me, zimoneOracle, nil,
		game.Face{Name: "Zimone the Calculating", TypeLine: "Legendary Creature — Human Warlock", ManaCost: "{U}{B}", Colors: []string{"U", "B"}, Power: -1, Toughness: 4},
		game.Face{Name: "Simple Subtraction", TypeLine: "Instant", ManaCost: "{1}{U}", Colors: []string{"U"}}))
}

// A mill of several cards is one trigger, and Zimone becomes prepared; the
// prepare spell's copy then gives a creature a perpetual -3/-0.
func TestZimoneBecomesPreparedWhenCardsAreMilledAndCastsSimpleSubtraction(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	zimone := zimoneOnBattlefield(g, me.ID)
	victim := effectstest.B12Creature(g, opp.ID, "Big Bear", "Creature — Bear", 4, 4)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		if err := g.MillNForEffect(me.ID, 3); err != nil {
			t.Fatalf("mill: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if n := effectstest.TriggersOnStackFrom(g, zimone); n != 1 {
		t.Fatalf("%d triggers for one mill of three, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.IsPreparedForEffect(zimone) {
		t.Fatal("Zimone did not become prepared")
	}
	cp, ok := effectstest.PrepareCopyOf(g, "Simple Subtraction")
	if !ok {
		t.Fatal("no Simple Subtraction copy in exile")
	}
	if err := effectstest.FraCastCopy(t, g, me, cp, effectstest.CardRefs(victim)...); err != nil {
		t.Fatalf("casting the prepare spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, victim); p != 1 || tough != 4 {
		t.Errorf("the target is %d/%d, want 1/4", p, tough)
	}
	if g.IsPreparedForEffect(zimone) {
		t.Error("casting the copy did not unprepare Zimone")
	}
}

// An opponent's mill does not prepare her.
func TestZimoneIgnoresAnOpponentsMill(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	zimone := zimoneOnBattlefield(g, me.ID)
	g.WithWriteLock(func() { _ = g.MillNForEffect(opp.ID, 2) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.IsPreparedForEffect(zimone) {
		t.Error("an opponent's mill prepared Zimone")
	}
}

// With power -1 she assigns 1 combat damage, not CR 510.1a's 0.
func TestZimoneAssignsCombatDamageAsThoughHerPowerWerePositive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	zimone := zimoneOnBattlefield(g, me.ID)
	life := opp.Life
	effectstest.AttackWith(t, g, opp.ID, zimone)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
}
