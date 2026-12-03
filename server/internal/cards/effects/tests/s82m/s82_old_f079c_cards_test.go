package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const f079ThrowShade = "6e529a01-adbe-49b7-a429-9b3e2894128a"

func TestF079ThrowShadeMakesTheShadeAndSacrificesItAtYourEndStepForDamage(t *testing.T) {
	f079Full(t, f079ThrowShade, "Throw Shade")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f079Seats(g)
	victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 2, 5)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Throw Shade", "Sorcery", f079ThrowShade, nil)
	effectstest.PassPriorityAroundTable(t, g)
	shades := effectstest.S46Tokens(g, me.ID, "Shade")
	if len(shades) != 1 {
		t.Fatalf("%d Shades, want 1", len(shades))
	}
	shade := shades[0].InstanceID
	if !effectstest.HasKeywordOf(g, shade, "haste") {
		t.Error("the Shade lacks haste")
	}
	c := effectstest.LayeredCard(t, g, shade)
	if !c.HasColor("B") || !c.HasColor("R") {
		t.Errorf("the Shade is not black and red: %v", c.Colors)
	}
	// {B}: +1/+1 until end of turn, twice, makes a 3/3.
	for i := 0; i < 2; i++ {
		effectstest.FloatMana(t, g, me, "{B}")
		if err := g.ActivateCatalogAbility(me.ID, shade, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("pump %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p, tough := effectstest.PtOf(t, g, shade); p != 3 || tough != 3 {
		t.Fatalf("the pumped Shade is %d/%d, want 3/3", p, tough)
	}
	effectstest.AdvanceToEndStep(t, g)
	// The pump lasts until end of turn, so the Shade is still a 3/3 when it
	// is sacrificed at the beginning of the end step.
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(shade) {
		t.Error("the Shade was not sacrificed")
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("my own creature was hurt")
	}
	if dmg := effectstest.DamageOn(t, g, victim); dmg != 3 {
		t.Errorf("the Ogre has %d damage, want 3 (the Shade's power)", dmg)
	}
}
