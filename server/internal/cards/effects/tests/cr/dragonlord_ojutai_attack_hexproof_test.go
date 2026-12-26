package testscr

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestDragonlordOjutaiLosesHexproofWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	opp := g.Seats[1]
	oj := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Dragonlord Ojutai", TypeLine: "Legendary Creature — Elder Dragon",
		OracleID: "654ff673-4630-4068-9bcf-e88a7877eb58", Power: 5, Toughness: 4, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	if !effectstest.Gl6HasKeyword(t, g, oj, game.KeywordHexproof) {
		t.Fatal("untapped Ojutai has no hexproof")
	}
	effectstest.DeclareAttack(t, g, opp.ID, oj)
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == oj && !c.Tapped {
			t.Fatal("not tapped")
		}
	}
	if effectstest.Gl6HasKeyword(t, g, oj, game.KeywordHexproof) {
		t.Error("attacking tapped Ojutai, but it kept hexproof until some unrelated event recomputed the layers")
	}
}
