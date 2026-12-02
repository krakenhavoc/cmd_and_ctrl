package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const hideSeekOracle = "60e59923-ecd9-457e-b772-693138e05ab2"

func TestHidePutsAnArtifactOrEnchantmentOnTheBottomOfItsOwnersLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rock := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "RW")
	id := effectstest.HandCardForTest(me, "Hide", "Instant", hideSeekOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("a plain creature was a legal target")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(rock)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(rock) {
		t.Fatal("the artifact stayed on the battlefield")
	}
	if len(opp.Library.Cards) == 0 || opp.Library.Cards[0].InstanceID != rock {
		t.Error("the artifact is not on the bottom of its owner's library")
	}
}

func TestSeekExilesACardFromTheOpponentsLibraryAndGainsItsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.SeedLibraryTop(opp, "Big Spell", "Sorcery", "")
	g.WithWriteLock(func() {
		for i := range opp.Library.Cards {
			if opp.Library.Cards[i].InstanceID == big {
				opp.Library.Cards[i].ManaCost = "{4}{R}"
			}
		}
	})
	life := me.Life
	effectstest.FloatForTest(g, me, "WB")
	id := effectstest.HandCardForTest(me, "Seek", "Instant", hideSeekOracle+"#1")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Fatal("Seek targeted its caster")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, big)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(big) {
		t.Fatal("the chosen card was not exiled")
	}
	if me.Life != life+5 {
		t.Errorf("life %d, want %d", me.Life, life+5)
	}
}
