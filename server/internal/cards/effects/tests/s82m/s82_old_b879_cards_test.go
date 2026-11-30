package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b879_cards_test.go — Legends enchantments, S82 OLD batch 879
// (#5639), played through the real catalog entries.

const (
	o879Quagmire        = "0fb54ed7-4c64-4029-b52d-2bf5343e7426"
	o879Undertow        = "1dc51112-ee5d-492a-9c79-80ebcad60bc8"
	o879GreatWall       = "232d7613-4156-4bf5-9746-97fc79e4193d"
	o879Moat            = "42208fea-8c24-451f-861d-6d70c0a7a502"
	o879Deadfall        = "6a7d6bb7-d6ad-48a4-8923-4083e0c90786"
	o879Crevasse        = "6d03297b-fa54-438e-99c8-37f92163aeff"
	o879InvokePrejudice = "854ad486-0c59-4c57-9a76-ab1dff0ff37c"
)

func TestS82OldB879CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o879Quagmire: "Quagmire", o879Undertow: "Undertow", o879GreatWall: "Great Wall", o879Moat: "Moat",
		o879Deadfall: "Deadfall", o879Crevasse: "Crevasse", o879InvokePrejudice: "Invoke Prejudice",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestS82OldB879WalkEnchantmentsLetThatWalkerBeBlockedOnly(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, walk, land string
	}{
		{"Deadfall", o879Deadfall, "forestwalk", "Forest"},
		{"Quagmire", o879Quagmire, "swampwalk", "Swamp"},
		{"Crevasse", o879Crevasse, "mountainwalk", "Mountain"},
		{"Great Wall", o879GreatWall, "plainswalk", "Plains"},
		{"Undertow", o879Undertow, "islandwalk", "Island"},
	} {
		for _, withCard := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			walker := effectstest.Pr7bCreature(g, me.ID, "Walker", 2, "{1}", []string{"G"}, tc.walk)
			effectstest.BlbB1Push(g, opp.ID, tc.land, "Basic Land — "+tc.land, "", 0, 0)
			blocker := effectstest.B16Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2, "G")
			if withCard {
				effectstest.B12Push(g, opp.ID, tc.name, "Enchantment", tc.oracle, 0, 0)
			}
			effectstest.AdvanceToMain(t, g)
			effectstest.DeclareAttack(t, g, opp.ID, walker)
			effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
			err := g.DeclareBlocker(blocker, walker)
			if withCard && err != nil {
				t.Errorf("%s: with the enchantment the %s creature could not be blocked: %v", tc.name, tc.walk, err)
			}
			if !withCard && err == nil {
				t.Errorf("%s: without the enchantment a %s creature was blocked by a player with a %s", tc.name, tc.walk, tc.land)
			}
			if withCard && !effectstest.HasKeywordOnBattlefield(t, g, walker, tc.walk) {
				t.Errorf("%s removed the keyword; it only waives the evasion", tc.name)
			}
		}
	}
}

func TestS82OldB879MoatStopsCreaturesWithoutFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	walker := effectstest.B16Creature(g, me.ID, "Walker", "Creature — Bear", 2, 2, "G")
	flyer := effectstest.Pr7bCreature(g, me.ID, "Flyer", 2, "{1}", []string{"U"}, "flying")
	effectstest.B12Push(g, opp.ID, "Moat", "Enchantment", o879Moat, 0, 0)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(walker, opp.ID); err == nil {
		t.Error("a creature without flying attacked under Moat")
	}
	if err := g.DeclareAttacker(flyer, opp.ID); err != nil {
		t.Errorf("a creature with flying could not attack under Moat: %v", err)
	}
}

func TestS82OldB879InvokePrejudiceTaxesCreatureSpellsThatShareNoColour(t *testing.T) {
	for _, tc := range []struct {
		name   string
		colors []string
		taxed  bool
	}{
		{"red creature", []string{"R"}, true},
		{"colourless creature", nil, true},
		{"green creature", []string{"G"}, false},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.B12Push(g, opp.ID, "Invoke Prejudice", "Enchantment", o879InvokePrejudice, 0, 0)
		effectstest.B16Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1, "G")
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Test Creature", TypeLine: "Creature — Test", ManaCost: "{1}{R}", Colors: tc.colors,
			Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatMana(t, g, me, "{R}{R}")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.HasPayUnlessFor(g, me.ID); got != tc.taxed {
			t.Fatalf("%s: tax asked = %v, want %v", tc.name, got, tc.taxed)
		}
		if tc.taxed {
			effectstest.AnswerPayUnless(t, g, me.ID, false)
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(id) {
				t.Errorf("%s: the creature resolved though the {2} was declined", tc.name)
			}
		} else if !g.Battlefield.Contains(id) {
			t.Errorf("%s: the creature did not resolve", tc.name)
		}
	}
}
