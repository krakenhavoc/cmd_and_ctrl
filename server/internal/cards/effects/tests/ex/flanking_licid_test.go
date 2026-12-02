package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const flankingLicidOracle = "36596e3b-786c-40b7-94e7-333513e393ac"

// The printed "Summon Licid" line makes a creature spell and a creature
// permanent (CR Glossary, "Summon (Obsolete)").
func TestFlankingLicidCastsAsACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastAndResolveCreature(t, g, "Flanking Licid", "Summon Licid", flankingLicidOracle)
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok || !c.IsCreature() || !c.HasSubtype("Licid") {
		t.Fatalf("Flanking Licid is not a Licid creature on the battlefield (on %v)", ok)
	}
}

func TestFlankingLicidGivesFlankingAndEnds(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	licid := effectstest.B12Push(g, me.ID, "Flanking Licid", "Summon Licid", flankingLicidOracle, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if l, _ := effectstest.BattlefieldCard(g, licid); !l.IsCreature() {
		t.Fatal("Flanking Licid is not a creature")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, licid, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "R")
	l, _ := effectstest.BattlefieldCard(g, licid)
	if !l.IsAura() || l.IsCreature() || l.AttachedTo.ID != bear {
		t.Fatalf("not an Aura on the Bear (aura %v, creature %v, attached %+v)", l.IsAura(), l.IsCreature(), l.AttachedTo)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flanking") {
		t.Fatal("the enchanted creature lacks flanking")
	}
	effectstest.B06AddMana(me, "R")
	if err := g.PerformSpecialAction(me.ID, licid, game.SpecialActionEndEffect, game.SpecialActionParams{}); err != nil {
		t.Fatalf("end_effect: %v", err)
	}
	l, _ = effectstest.BattlefieldCard(g, licid)
	if l.IsAura() || !l.IsCreature() || l.IsAttached() {
		t.Error("after ending, Flanking Licid is not an unattached creature")
	}
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "flanking") {
		t.Error("flanking outlasted the effect")
	}
}
