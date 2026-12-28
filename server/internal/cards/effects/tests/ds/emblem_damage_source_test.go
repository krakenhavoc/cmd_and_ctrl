package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// emblem_damage_source_test.go: an emblem is the source of the damage its
// ability deals ("this emblem deals 5 damage to any target"), and its owner
// controls it. An emblem is outside the card index, so its damage used to
// arrive with no source at all: "a source you control" doublers and triplers,
// "a source an opponent controls" preventions and protection from everything
// all ignored it.

// chandraEmblemShoots gives seat 0 Chandra's emblem, runs `setup`, then has
// seat 0 cast a spell and aim the emblem's 5 damage at seat 1.
func chandraEmblemShoots(t *testing.T, setup func(g *game.Game, me, opp *game.Player)) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	name := "Chandra, Torch of Defiance"
	chandra := effectstest.PushWalkerForTest(g, me.ID, name, effectstest.OracleByName(name), 7)
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.B16Activate(t, g, me.ID, chandra, 3, game.ActivateAbilityParams{})
	setup(g, me, opp)
	effectstest.B20CastCreature(t, g, me, "Test Bear", "Creature — Bear", "", 2, 2)
	c := effectstest.PassUntilPickTarget(t, g, me.ID)
	if c == nil {
		t.Fatal("the emblem did not trigger")
	}
	if err := g.ResolvePickTarget(c.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp
}

func TestEmblemDamageIsFromASourceItsOwnerControls(t *testing.T) {
	put := func(g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
		return effectstest.PushCatalogPermanent(g, p.ID, name, typeLine, effectstest.OracleByName(name), false)
	}
	for _, tc := range []struct {
		name  string
		setup func(g *game.Game, me, opp *game.Player)
		want  int
	}{
		{"alone", func(*game.Game, *game.Player, *game.Player) {}, 5},
		{"Fiery Emancipation triples it", func(g *game.Game, me, _ *game.Player) {
			put(g, me, "Fiery Emancipation", "Enchantment")
		}, 15},
		{"an opponent's Fiery Emancipation does not", func(g *game.Game, _, opp *game.Player) {
			put(g, opp, "Fiery Emancipation", "Enchantment")
		}, 5},
		{"Fated Firepower adds its counters", func(g *game.Game, me, _ *game.Player) {
			id := put(g, me, "Fated Firepower", "Enchantment")
			g.WithWriteLock(func() { _ = g.AddCounterForEffect(id, "fire", 2) })
		}, 7},
		{"Torbran does not: the emblem is colorless", func(g *game.Game, me, _ *game.Player) {
			put(g, me, "Torbran, Thane of Red Fell", "Legendary Creature — Dwarf Noble")
		}, 5},
		{"Protection of the Hekma prevents 1", func(g *game.Game, _, opp *game.Player) {
			put(g, opp, "Protection of the Hekma", "Enchantment")
		}, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, opp := chandraEmblemShoots(t, tc.setup)
			if got := 40 - opp.Life; got != tc.want {
				t.Errorf("the emblem dealt %d, want %d", got, tc.want)
			}
		})
	}
}

// Chandra, Awakened Inferno's emblem targets nothing ("this emblem deals 1
// damage to you"), so a player with protection from everything is still asked
// for it, and the protection prevents it.
func TestProtectionFromEverythingPreventsEmblemDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	name := "Chandra, Awakened Inferno"
	chandra := effectstest.PushWalkerForTest(g, me.ID, name, effectstest.OracleByName(name), 6)
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.B16Activate(t, g, me.ID, chandra, 0, game.ActivateAbilityParams{})
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if g.Stack.Size() == 0 && len(g.StackMeta) == 0 {
		t.Fatal("the emblem's upkeep ability is not on the stack")
	}
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Controller: opp.ID})
		if err := (effects.GainPlayerKeyword{
			Player: opp.ID, Keyword: effects.ProtectionFromEverything,
			Label: "protection from everything", Duration: effects.DurationUntilYourNextTurn(ctx, opp.ID),
		}).Apply(ctx); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 40 {
		t.Errorf("a player with protection from everything is at %d after the emblem's damage, want 40", opp.Life)
	}
}
