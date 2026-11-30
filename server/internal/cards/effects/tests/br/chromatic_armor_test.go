package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// chromatic_armor_test.go — #5458 (S82): "As this Aura enters, choose a
// color. This Aura enters with a sleight counter on it. Prevent all damage
// that would be dealt to enchanted creature by sources of the last chosen
// color. {X}: Put a sleight counter on this Aura and choose a color. X is
// the number of sleight counters on this Aura."

const chromaticArmorOracle = "65b3a40e-1d2b-4b24-996f-c935414ded7d"

func chromaticBolt(t *testing.T, g *game.Game, me *game.Player, target game.TargetRef) {
	t.Helper()
	bolt := effectstest.PutInHand(me, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", OracleID: effectstest.LightningBoltOracle, Colors: []string{"R"}, ManaCost: "{R}"})
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{target}}); err != nil {
		t.Fatalf("cast Bolt: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// The clause it was skipped for: X is the number of sleight counters, so
// the first activation costs {1} and the second {2}; each picks the colour
// the prevention reads from then on.
func TestChromaticArmorXIsTheSleightCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 9)
	aura := effectstest.Enchant(t, g, "Chromatic Armor", chromaticArmorOracle, bear)
	effectstest.AnswerColor(t, g, me.ID, "G")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, aura, "sleight"); got != 1 {
		t.Fatalf("Chromatic Armor entered with %d sleight counters, want 1", got)
	}
	effectstest.AdvanceToMain(t, g)
	// Green chosen: a red Bolt is not prevented.
	chromaticBolt(t, g, me, game.TargetRef{Kind: game.TargetCard, ID: bear})
	if got := effectstest.DamageOn(t, g, bear); got != 3 {
		t.Fatalf("the Bear has %d damage with green chosen, want 3", got)
	}

	// {X} with one counter is {1}: an empty pool can't pay it.
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with nothing to pay {1}")
	}
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("pay {1}: %v", err)
	}
	if me.ManaPool.Total() != 0 {
		t.Fatalf("pool %v, want {1} spent", me.ManaPool)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, aura, "sleight"); got != 2 {
		t.Fatalf("%d sleight counters, want 2", got)
	}
	// Red is now the last chosen colour: the next Bolt is prevented.
	chromaticBolt(t, g, me, game.TargetRef{Kind: game.TargetCard, ID: bear})
	if got := effectstest.DamageOn(t, g, bear); got != 3 {
		t.Errorf("the Bear has %d damage after red was chosen, want still 3", got)
	}
	// Two counters: {X} is now {2}; {1} doesn't pay it.
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("{1} paid an {X} of 2")
	}
}
