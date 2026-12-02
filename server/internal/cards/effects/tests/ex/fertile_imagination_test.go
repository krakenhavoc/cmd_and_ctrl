package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const fertileImaginationOracle = "8808595b-5d77-4382-ae1e-9609e1da65ef"

func fertileImaginationCast(t *testing.T, typeIndex int, hand ...[2]string) (g *game.Game, me *game.Player, saprolings int) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	opp := g.Seats[1]
	opp.Hand.Cards = nil
	for _, c := range hand {
		effectstest.HandCardOf(g, opp, c[0], c[1], "", "")
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCGG")
	id := effectstest.HandCardOf(g, me, "Fertile Imagination", "Sorcery", "{2}{G}{G}", fertileImaginationOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, typeIndex)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Saproling" && c.Controller == me.ID {
			saprolings++
		}
	}
	for _, c := range opp.Hand.Cards {
		if !c.IsKnownTo(me.ID) {
			t.Errorf("%s was not revealed", c.Name)
		}
	}
	return g, me, saprolings
}

func TestFertileImaginationMakesTwoSaprolingsPerCardOfTheChosenType(t *testing.T) {
	// Index 2 is Creature: two creature cards (one is also an artifact).
	_, _, n := fertileImaginationCast(t, 2, [2]string{"Wolf", "Creature — Wolf"}, [2]string{"Bear", "Artifact Creature — Bear"}, [2]string{"Forest", "Basic Land — Forest"})
	if n != 4 {
		t.Errorf("%d Saprolings, want 4", n)
	}
	// Index 0 is Artifact: the artifact creature counts once.
	_, _, n = fertileImaginationCast(t, 0, [2]string{"Wolf", "Creature — Wolf"}, [2]string{"Bear", "Artifact Creature — Bear"})
	if n != 2 {
		t.Errorf("artifact: %d Saprolings, want 2", n)
	}
}

func TestFertileImaginationWithNoCardOfTheTypeMakesNothing(t *testing.T) {
	_, _, n := fertileImaginationCast(t, 6, [2]string{"Wolf", "Creature — Wolf"})
	if n != 0 {
		t.Errorf("%d Saprolings from a hand with no land", n)
	}
}

func TestFertileImaginationTargetsOnlyAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCGG")
	id := effectstest.HandCardOf(g, me, "Fertile Imagination", "Sorcery", "{2}{G}{G}", fertileImaginationOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Error("targeted its own caster")
	}
}
