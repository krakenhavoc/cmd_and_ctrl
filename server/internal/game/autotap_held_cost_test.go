package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// autotap_held_cost_test.go — #7677: a held card is weighed at what it
// costs to cast now, not at its printed cost.

const testHeldCostElectromancer = "test-7677-electromancer"

// electromancerInstantsAndSorceries is Goblin Electromancer's {1} less.
func withElectromancer(t *testing.T) {
	t.Helper()
	withCatalogCostModifiers(t, modifiersFor(testHeldCostElectromancer, CostModifier{
		Kind:  CostReduction,
		Label: "Instant and sorcery spells you cast cost {1} less",
		AppliesTo: func(q CostQuery) bool {
			return q.Controller == q.Source.Controller && (q.Card.IsInstant() || q.Card.IsSorcery())
		},
		Amount: func(CostQuery) int { return 1 },
	}))
}

// sameNames reports whether the plan taps exactly the named permanents,
// a name listed once however many of it are tapped.
func sameNames(got map[string]bool, want ...string) bool {
	n := 0
	for _, w := range want {
		if !got[w] {
			return false
		}
		n++
	}
	return n == len(got)
}

// The issue's first board: {2} from Llanowar Elves, an Island, a Mountain
// and a Plains, with Izzet Charm {U}{R} in hand and Kinnan {G}{U} in the
// command zone, cast once already. At {2}{G}{U} he is out of reach of the
// two mana left, so the Island and the Mountain stay for the Charm.
func TestAutoTapKeepsNothingForACommanderItsTaxPutsOutOfReach(t *testing.T) {
	for _, tc := range []struct {
		name  string
		casts int
		want  []string
	}{
		{"taxed", 1, []string{"Llanowar Elves", "Plains"}},
		// The guard: untaxed, he is as castable as the Charm, and the
		// plan that spares the Elves wins, as before.
		{"untaxed", 0, []string{"Mountain", "Plains"}},
	} {
		for _, order := range landOrders {
			g, p := heldTimingBoard(t, true)
			pushIntrinsicPermanent(g, p, "Llanowar Elves", "Creature — Elf Druid",
				[]ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}, []string{"haste"})
			for _, n := range order {
				if n == "Forest" {
					n = "Plains"
				}
				pushLands(t, g, p, n)
			}
			pushHandSpell(p, "Izzet Charm", "Instant", "{U}{R}")
			kinnan := NewCommander("Kinnan, Bonder Prodigy", p.ID)
			kinnan.TypeLine, kinnan.ManaCost = "Legendary Creature — Human Druid", "{G}{U}"
			p.Command.Cards = []Card{kinnan}
			if tc.casts > 0 {
				p.CommanderCasts[kinnan.InstanceID] = tc.casts
			}
			if got := paidLands(t, g, p, "Artifact", "{2}"); !sameNames(got, tc.want...) {
				t.Errorf("%s, lands %v: tapped %v, want %v", tc.name, order, got, tc.want)
			}
		}
	}
}

// The issue's second board: {3} beside Goblin Electromancer from a
// Mountain, a Taiga, two Tundras and Wastes, with Strategic Planning
// {1}{U} and Cultivate {2}{G} held. At {U} and {1}{G} the Taiga and one
// Tundra leave either castable.
func TestAutoTapKeepsManaForACardACostReducerBringsIntoReach(t *testing.T) {
	withElectromancer(t)
	dual := func(a, b string) []ManaAbilityShape {
		return []ManaAbilityShape{{TapCost: true, Produced: "{" + a + "|" + b + "}", Label: "Add " + a + " or " + b}}
	}
	lands := map[string][]ManaAbilityShape{
		"Mountain": {{TapCost: true, Produced: "{R}", Label: "Add {R}"}},
		"Taiga":    dual("R", "G"),
		"Tundra":   dual("W", "U"),
		"Wastes":   {{TapCost: true, Produced: "{C}", Label: "Add {C}"}},
	}
	for _, reversed := range []bool{false, true} {
		g, p := heldTimingBoard(t, true)
		modifierSource(t, g, p, "Goblin Electromancer", testHeldCostElectromancer)
		order := []string{"Mountain", "Taiga", "Tundra", "Tundra", "Wastes"}
		if reversed {
			slices.Reverse(order)
		}
		for _, n := range order {
			pushIntrinsicPermanent(g, p, n, "Land", lands[n], nil)
		}
		pushHandSpell(p, "Strategic Planning", "Sorcery", "{1}{U}")
		pushHandSpell(p, "Cultivate", "Sorcery", "{2}{G}")
		if got := paidLands(t, g, p, "Artifact", "{3}"); !sameNames(got, "Mountain", "Tundra", "Wastes") {
			t.Errorf("reversed=%v: tapped %v, want the Mountain, a Tundra and the Wastes", reversed, got)
		}
	}
}

// heldCostLocked: the tax and the board's modifiers are in it, a card
// nothing touches keeps its printed cost, and so does one that only a
// "next spell" promise reprices, which this payment may be about to spend.
func TestHeldCostIsWhatTheCardCostsNow(t *testing.T) {
	withElectromancer(t)
	g, p := heldTimingBoard(t, true)
	modifierSource(t, g, p, "Goblin Electromancer", testHeldCostElectromancer)
	commander := NewCommander("Kinnan, Bonder Prodigy", p.ID)
	commander.TypeLine, commander.ManaCost = "Legendary Creature — Human Druid", "{G}{U}"
	p.Command.Cards = []Card{commander}
	p.CommanderCasts[commander.InstanceID] = 2
	pushHandSpell(p, "Planning", "Sorcery", "{1}{U}")
	pushHandSpell(p, "Bear", "Creature — Bear", "{1}{G}")
	planning, bear := p.Hand.Cards[0], p.Hand.Cards[1]
	want := func(what string, c Card, zone ZoneKind, generic int) {
		t.Helper()
		g.ReadSnapshot(func() {
			cost, ok := g.heldCostLocked(p.ID, &c, zone)
			if !ok || cost.Generic != generic {
				t.Errorf("%s: generic %d ok=%v, want %d", what, cost.Generic, ok, generic)
			}
		})
	}
	want("a commander cast twice", commander, ZoneCommand, 4)
	want("a sorcery beside Goblin Electromancer", planning, ZoneHand, 0)
	want("a creature nothing touches", bear, ZoneHand, 1)
	g.WithWriteLock(func() {
		g.GrantNextSpellPromiseForEffect(p.ID, NextSpellPromise{Reduce: 1, Text: "less"}, "Promise", uuid.New(), Duration{})
	})
	want("a creature under a next-spell promise", bear, ZoneHand, 1)
}
