package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cost_modifier_what_counts_test.go — #9405: whose permanents, which zone
// and which card a cost modifier counts.

func costCard(p *game.Player, name, typeLine, manaCost, oracle string) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: manaCost, OracleID: oracle, Owner: p.ID, Controller: p.ID}
}

func chargedFor(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) string {
	t.Helper()
	price, err := g.PriceCast(p.ID, c, params)
	if err != nil {
		t.Fatalf("PriceCast %s: %v", c.Name, err)
	}
	return price.Total.String()
}

// "This spell costs {1} less to cast for each permanent sacrificed this
// turn": by any player.
func TestBalrogCountsEveryPlayersSacrifices(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	balrog := costCard(me, "The Balrog, Durin's Bane", "Legendary Creature — Avatar Demon", "{5}{B}{R}", "d113af33-d75d-44e4-a8dc-31f8984edc42")
	want := []string{"{5}{B}{R}", "{4}{B}{R}", "{3}{B}{R}"}
	for i, p := range []*game.Player{nil, opp, me} {
		if p != nil {
			fodder := effectstest.B12Creature(g, p.ID, "Fodder", "Creature — Goblin", 1, 1)
			g.WithWriteLock(func() {
				if err := g.SacrificePermanentForEffect(fodder); err != nil {
					t.Fatalf("sacrifice: %v", err)
				}
			})
		}
		if got := chargedFor(t, g, me, balrog, game.CastSpellParams{}); got != want[i] {
			t.Errorf("after %d sacrifices The Balrog costs %s, want %s", i, got, want[i])
		}
	}
}

// CR 109.2: "for each creature it targets" is a creature on the
// battlefield, not a creature card in a graveyard or a creature spell.
func TestBattlefieldThaumaturgeCountsCreaturesOnTheBattlefieldOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Battlefield Thaumaturge", "Creature — Human Wizard", "70d2f5f7-f727-48e1-9532-8d365b1c1ae5", 2, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	dead, spell := costCard(me, "Dead Bear", "Creature — Bear", "{1}{G}", ""), costCard(me, "Bear Spell", "Creature — Bear", "{1}{G}", "")
	me.Graveyard.PushTop(dead)
	g.WithWriteLock(func() { g.Stack.PushTop(spell) })
	for _, tc := range []struct {
		name   string
		target uuid.UUID
		want   string
	}{{"a creature", bear, "{2}{B}"}, {"a creature card in a graveyard", dead.InstanceID, "{3}{B}"}, {"a creature spell", spell.InstanceID, "{3}{B}"}} {
		c := costCard(me, "Spell", "Sorcery", "{3}{B}", "")
		if got := chargedFor(t, g, me, c, game.CastSpellParams{Targets: effectstest.CardTarget(tc.target)}); got != tc.want {
			t.Errorf("a sorcery targeting %s costs %s, want %s", tc.name, got, tc.want)
		}
	}
}

// CR 604.3: a characteristic-defining ability works in every zone, so
// Tarmogoyf's toughness is greater than its power in the hand.
func TestDoranDiscountsACreatureWhoseOwnTextSetsItsToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Doran, Besieged by Time", "Legendary Creature — Treefolk Druid", "dd35a377-0865-4b25-bd0f-aaead29a9f0e", 0, 5)
	goyf := costCard(me, "Tarmogoyf", "Creature — Lhurgoyf", "{1}{G}", "45900b2f-f6a9-4c42-9642-008f3c1cf6dd")
	if got := chargedFor(t, g, me, goyf, game.CastSpellParams{}); got != "{G}" {
		t.Errorf("Tarmogoyf costs %s, want {G}", got)
	}
}

// CR 601.2a: the card being cast is on the stack before CR 601.2f totals its
// cost, so a spell cast from a graveyard doesn't count itself there. Each
// graveyard is one card short of a (bigger) discount.
func TestSpellCastFromAGraveyardDoesNotCountItself(t *testing.T) {
	threeTypes := []string{"Artifact", "Land", "Enchantment"}
	eight := []string{"Land", "Land", "Land", "Land", "Land", "Land", "Land", "Land"}
	for _, tc := range []struct {
		name, oracle, typeLine string
		graveyard              []string
	}{
		{"Hollow Marauder", "1a4075f3-6c18-4cbe-99e0-f403dd78a7b0", "Creature — Specter Rogue", nil},
		{"The Capitoline Triad", "e0321049-a3ed-4378-b607-7fb190b6f0fd", "Legendary Creature — God", nil},
		{"Tecton, Malignant Ruin", "2ffc69c3-04bf-4f28-8739-fffd13350300", "Legendary Creature — Elemental Kraken", nil},
		{"Chitin Gravestalker", "acac15c8-877d-49d4-9b42-90181c05a684", "Creature — Insect Warrior", nil},
		{"Hearth Elemental", "f01cf0c5-0ac6-4ad3-8642-dd21c8e8563e", "Creature — Elemental", nil},
		{"Dusk Feaster", "3d56d82b-03a6-41cf-9833-c4efd8be6ea7", "Creature — Vampire", threeTypes},
		{"Drag to the Roots", "ef4c478c-7019-4ec0-8edf-2a3078a8e97a", "Instant", threeTypes},
		{"Scour the Laboratory", "983c5c59-806c-4430-adec-c91a099c8d41", "Instant", threeTypes},
		{"Capricious Hellraiser", "eb7b024c-da9b-4544-8648-0ac0395cf7fc", "Creature — Dragon", eight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			for _, tl := range tc.graveyard {
				me.Graveyard.PushTop(costCard(me, "Filler", tl, "", ""))
			}
			c := costCard(me, tc.name, tc.typeLine, "{9}{B}", tc.oracle)
			if tc.name == "Hearth Elemental" {
				c.Layout = game.LayoutAdventure
			}
			me.Graveyard.PushTop(c)
			if got := chargedFor(t, g, me, c, game.CastSpellParams{FromZone: "graveyard"}); got != "{9}{B}" {
				t.Errorf("cast from the graveyard it costs %s, want {9}{B}", got)
			}
			// One more of what it counts, and the discount is there.
			me.Graveyard.PushTop(costCard(me, "Another", "Legendary Artifact Creature — Bear", "", ""))
			me.Graveyard.PushTop(costCard(me, "Another", "Sorcery", "", ""))
			if got := chargedFor(t, g, me, c, game.CastSpellParams{FromZone: "graveyard"}); got == "{9}{B}" {
				t.Error("no discount with other cards to count")
			}
		})
	}
}

// Every catalog cost modifier whose answer moves with the announced X says
// so (ReadsSpellX, #9406): the engine hides the X from one that doesn't,
// and the enumerator prices the spell at X = 0.
func TestCostModifiersThatReadXDeclareIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	readers := 0
	for _, spec := range effects.All() {
		for _, m := range append(append([]game.CostModifier(nil), spec.CostModifiers...), spec.SelfCostModifiers...) {
			if m.Activations || m.SpecialActions || !modifierMovesWithX(g, m, me, opp) {
				continue
			}
			readers++
			if !m.ReadsX {
				t.Errorf("%s: %q reads the announced X without ReadsSpellX", spec.Name, m.Label)
			}
		}
	}
	if readers < 7 {
		t.Errorf("found %d modifiers that read X, want at least the 7 known ones: the probe has gone blind", readers)
	}
}

func modifierMovesWithX(g *game.Game, m game.CostModifier, me, opp *game.Player) (moves bool) {
	ask := func(caster *game.Player, typeLine string, colors []string, x int) (n int) {
		// A probe with no targets or board may be outside what a modifier
		// expects; that one is no X reader either way.
		defer func() { _ = recover() }()
		q := game.CostQuery{Game: g, Controller: caster.ID, FromZone: game.ZoneHand, XValue: x,
			Card:   game.Card{InstanceID: uuid.New(), TypeLine: typeLine, ManaCost: "{X}", Colors: colors, Owner: caster.ID, Controller: caster.ID},
			Source: game.Card{InstanceID: uuid.New(), TypeLine: "Creature — Bear", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID}}
		if (m.AppliesTo != nil && !m.AppliesTo(q)) || m.Amount == nil {
			return 0
		}
		return m.Amount(q)
	}
	g.WithWriteLock(func() {
		for _, caster := range []*game.Player{me, opp} {
			for _, tl := range []string{"Instant", "Artifact Creature — Elf"} {
				for _, colors := range [][]string{nil, {"W", "U", "B", "R", "G"}} {
					moves = moves || ask(caster, tl, colors, 0) != ask(caster, tl, colors, 20)
				}
			}
		}
	})
	return moves
}
