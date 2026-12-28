package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// equipped_creature_that_attacked_test.go — "Whenever equipped creature
// attacks, … it": "it" is the creature that attacked, also when the Equipment
// is moved to another creature before the ability resolves.

// attackThenMoveTheEquipment attacks with an equipped Bear, answers the
// trigger with Magnetic Theft moving the Equipment to an Ox, and resolves
// everything.
func attackThenMoveTheEquipment(t *testing.T, name, oracle string) (g *game.Game, bear, ox uuid.UUID) {
	t.Helper()
	const magneticTheft = "9b22cc97-003f-4227-acdc-7a0857674b67"
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear = effectstest.SeedBear(g, me.ID)
	ox = effectstest.B12Creature(g, me.ID, "Ox", "Creature — Ox", 3, 3)
	eq := effectstest.SeedEquipment(g, me.ID, name, oracle)
	effectstest.AdvanceToMain(t, g)
	effectstest.EquipTo(t, g, me.ID, eq, bear)
	if err := g.TapCard(ox, true); err != nil {
		t.Fatal(err)
	}
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, bear)
	if effectstest.TriggerOnStack(g, eq) == nil {
		t.Fatalf("%s did not trigger", name)
	}
	theft := game.Card{InstanceID: uuid.New(), Name: "Magnetic Theft", TypeLine: "Instant", OracleID: magneticTheft,
		ManaCost: "{R}", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(theft)
	if err := g.CastSpell(me.ID, theft.InstanceID, game.CastSpellParams{Targets: effectstest.CardTargets(eq, ox)}); err != nil {
		t.Fatalf("cast Magnetic Theft: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AttachedTo(t, g, eq, ox) {
		t.Fatalf("setup: %s did not move", name)
	}
	return g, bear, ox
}

func TestTwoHandedAxeDoublesTheCreatureThatAttacked(t *testing.T) {
	g, bear, ox := attackThenMoveTheEquipment(t, "Two-Handed Axe", "b012cec9-2aff-4dfb-8db1-61e830c33926")
	if got := effectstest.EffectivePower(t, g, bear); got != 4 {
		t.Errorf("the 2/2 that attacked has power %d, want 4", got)
	}
	if got := effectstest.EffectivePower(t, g, ox); got != 3 {
		t.Errorf("the 3/3 that did not attack has power %d, want 3", got)
	}
}

func TestGenjiGloveUntapsTheCreatureThatAttacked(t *testing.T) {
	g, bear, ox := attackThenMoveTheEquipment(t, "Genji Glove", "8242cd78-6675-43b5-8924-0a88c3aa6f76")
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Tapped {
		t.Error("the creature that attacked stayed tapped")
	}
	if c, _ := effectstest.BattlefieldCard(g, ox); !c.Tapped {
		t.Error("the creature the Glove moved to was untapped")
	}
}
