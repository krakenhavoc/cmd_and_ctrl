package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const assWhuppinOracle = "630fd1ec-0d1a-45b7-84ae-0b00a6112685"

func assWhuppinPermanent(g *game.Game, owner uuid.UUID, name string, printed *game.PrintedFacts) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: owner, Controller: owner, Printed: printed,
	})
}

func assWhuppinInHand(p *game.Player) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Ass Whuppin'", TypeLine: "Sorcery", ManaCost: "{1}{W}{B}",
		OracleID: assWhuppinOracle, Owner: p.ID, Controller: p.ID,
	})
	return id
}

// "Destroy target silver-bordered or acorn permanent": a silver-bordered
// permanent and an acorn one are legal targets; a black-bordered one and
// a token (no printing) are not. The chosen one is destroyed.
func TestAssWhuppinDestroysASilverBorderedOrAcornPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	silver := assWhuppinPermanent(g, opp.ID, "Silver Bear", &game.PrintedFacts{BorderColor: "silver"})
	acorn := assWhuppinPermanent(g, opp.ID, "Acorn Bear", &game.PrintedFacts{BorderColor: "black", SecurityStamp: "acorn"})
	black := assWhuppinPermanent(g, opp.ID, "Black Bear", &game.PrintedFacts{BorderColor: "black", SecurityStamp: "oval"})
	token := assWhuppinPermanent(g, opp.ID, "Bear Token", nil)

	effectstest.AdvanceToMain(t, g)
	for _, bad := range []uuid.UUID{black, token} {
		id := assWhuppinInHand(me)
		effectstest.B06AddMana(me, "C", "W", "B")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bad)}); err == nil {
			t.Fatalf("%v is not silver-bordered or acorn, yet it was targeted", bad)
		}
	}

	id := assWhuppinInHand(me)
	effectstest.B06AddMana(me, "C", "W", "B")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(acorn)}); err != nil {
		t.Fatalf("CastSpell at the acorn permanent: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	if g.Battlefield.Contains(acorn) {
		t.Error("the acorn permanent is destroyed")
	}
	if !g.Battlefield.Contains(silver) || !g.Battlefield.Contains(black) {
		t.Error("only the target is destroyed")
	}
}
