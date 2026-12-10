package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const superSecretTechOracle = "56bb1d43-17cf-420e-8650-eef943a4cb14"

func superSecretHandCard(p *game.Player, name string, foil bool) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Colors: []string{"G"},
		Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID,
		Printed: &game.PrintedFacts{SetCode: "x", Foil: foil},
	})
	return id
}

// A premium (foil-marked) creature spell costs {1} less and the creature
// gets +1/+1, an opponent's too; a non-foil one gets neither.
func TestSuperSecretTechDiscountsAndPumpsPremiumCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Super Secret Tech", "Artifact", superSecretTechOracle, false)
	effectstest.AdvanceToMain(t, g)

	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{G}{G}"); err != nil {
		t.Fatal(err)
	}
	plain := superSecretHandCard(me, "Plain Bear", false)
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a {2}{G} non-premium creature was cast with {G}{G}")
	}
	foil := superSecretHandCard(me, "Foil Bear", true)
	if err := g.CastSpell(me.ID, foil, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a {2}{G} premium creature with {G}{G}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, foil); p != 3 || tough != 3 {
		t.Errorf("premium creature P/T %d/%d, want 3/3", p, tough)
	}

	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Foil Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: opp.ID, Controller: opp.ID, Printed: &game.PrintedFacts{Foil: true},
	})
	plainOnField := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 3 || tough != 3 {
		t.Errorf("an opponent's premium creature P/T %d/%d, want 3/3", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, plainOnField); p != 2 || tough != 2 {
		t.Errorf("a non-premium creature P/T %d/%d, want 2/2", p, tough)
	}
}
