package testsds

import (
	"errors"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d129 (#5472): Ent-Draught Basin and Wizard's Rockets.

const (
	d129BasinOracle   = "02acf8b2-6108-4496-9803-7199ca7e199a"
	d129RocketsOracle = "755153b5-81b8-4ebc-b6f8-9296654fcaa4"
)

func TestD129EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d129BasinOracle:   "Ent-Draught Basin",
		d129RocketsOracle: "Wizard's Rockets",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q completeness %v caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "{X}, {T}: … target creature with power X": X = 2 admits the 2/2 and refuses
// the 3/3; the 2/2 gets the counter. Sorcery speed only.
func TestD129BasinPutsACounterOnACreatureWithPowerX(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	basin := effectstest.PushCatalogPermanent(g, me.ID, "Ent-Draught Basin", "Artifact", d129BasinOracle, false)
	two := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	three := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", Power: 3, Toughness: 3})
	effectstest.FloatMana(t, g, me, "{C}{C}")
	err := g.ActivateCatalogAbility(me.ID, basin, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: effectstest.B16TargetCard(three)})
	if !errors.Is(err, game.ErrIllegalTarget) && !errors.Is(err, game.ErrInvalidParam) {
		t.Fatalf("X=2 at a 3/3: err %v, want an illegal-target refusal", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, basin, 0, game.ActivateAbilityParams{Strict: true, XValue: 2, Targets: effectstest.B16TargetCard(two)}); err != nil {
		t.Fatalf("X=2 at a 2/2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, two); c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("the 2/2 has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
	}
	if c, _ := effectstest.BattlefieldCard(g, three); c.Counters[game.CounterPlusOne] != 0 {
		t.Fatal("the 3/3 got a counter")
	}
}

// Wizard's Rockets: X = 2 spends two mana, sacrifices the artifact, adds two
// mana of the colours picked, and the graveyard trigger draws a card.
func TestD129RocketsAddsXManaSacrificesAndDraws(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	effectstest.AuraSeedLibrary(me, 3)
	rockets := effectstest.PushCatalogPermanent(g, me.ID, "Wizard's Rockets", "Artifact", d129RocketsOracle, false)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	hand := me.Hand.Size()
	if err := g.ActivateManaAbility(me.ID, rockets, 0, game.ManaAbilityParams{XValue: 2, Colors: []string{"R", "G"}}); err != nil {
		t.Fatalf("activate X=2: %v", err)
	}
	pool := map[string]int{}
	for _, tok := range me.ManaPool {
		pool[tok.Color] += tok.N()
	}
	if pool["R"] != 1 || pool["G"] != 1 || pool["C"] != 0 {
		t.Fatalf("pool %v, want one R and one G", pool)
	}
	if _, ok := effectstest.BattlefieldCard(g, rockets); ok {
		t.Fatal("the Rockets were not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d, want %d: the graveyard trigger did not draw", me.Hand.Size(), hand+1)
	}
}

// It enters tapped, so the {T} cost cannot be paid until it untaps.
func TestD129RocketsEntersTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastCatalogSpell(t, g, "Wizard's Rockets", "Artifact", d129RocketsOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok || !c.Tapped {
		t.Fatalf("on battlefield %v tapped %v, want an entered-tapped artifact", ok, c.Tapped)
	}
}
