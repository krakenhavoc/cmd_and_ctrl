package testss82v

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// subtypes_only_static_test.go — #8530. A layer-4 static that declares
// StaticAbility.SubtypesOnly is trusted by the trigger-order check never to
// make an entering token a land or a creature: Dryad of the Ilysian
// Grove's basic land types beside a landfall batch. A wrong declaration
// would let a land or creature entry filter be set aside beside a static
// that does, so every declaration in the catalog is held to it here.

// subtypesOnlySamples are the characteristics a declared static is applied
// to: a basic land, a nonbasic land, a creature token, an artifact token, a
// legendary enchantment and a planeswalker.
var subtypesOnlySamples = []game.Characteristic{
	{Types: []string{"Land"}, Subtypes: []string{"Forest"}, Supertypes: []string{"Basic"}},
	{Types: []string{"Land"}},
	{Types: []string{"Creature"}, Subtypes: []string{"Saproling"}, Power: 1, Toughness: 1},
	{Types: []string{"Artifact"}, Subtypes: []string{"Treasure"}},
	{Types: []string{"Enchantment"}, Supertypes: []string{"Legendary"}},
	{Types: []string{"Planeswalker"}, Subtypes: []string{"Ajani"}},
}

// subtypesOnlyApply applies st to a copy of each sample and reports
// whether it changed a card type, supertype or the all-creature-types bit
// on any (problems), and whether it changed a subtype on any.
func subtypesOnlyApply(t *testing.T, oracle, name string, st game.StaticAbility) (problems []string, subtypes bool) {
	t.Helper()
	if st.Apply == nil {
		return []string{"it has no Apply"}, false
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := effectstest.PushCatalogPermanent(g, me.ID, name, "Enchantment", oracle, false)
	source, _ := g.LookupCardForEffect(src)
	for _, s := range subtypesOnlySamples {
		c := s
		c.Types, c.Subtypes, c.Supertypes = slices.Clone(s.Types), slices.Clone(s.Subtypes), slices.Clone(s.Supertypes)
		target := game.Card{Name: "Probe", TypeLine: "Land", Controller: me.ID, Owner: me.ID}
		var panicked any
		func() {
			defer func() { panicked = recover() }()
			g.WithWriteLock(func() { st.Apply(&c, &target, g, &source) })
		}()
		if panicked != nil {
			problems = append(problems, fmt.Sprintf("its Apply panics on %v: %v", s.Types, panicked))
			continue
		}
		if !slices.Equal(c.Types, s.Types) || !slices.Equal(c.Supertypes, s.Supertypes) || c.AllCreatureTypes {
			problems = append(problems, fmt.Sprintf("it turns %v %v into %v %v", s.Supertypes, s.Types, c.Supertypes, c.Types))
		}
		subtypes = subtypes || !slices.Equal(c.Subtypes, s.Subtypes)
	}
	return problems, subtypes
}

func TestSubtypesOnlyStaticsChangeNoCardType(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if !st.SubtypesOnly {
				continue
			}
			declared++
			if st.Layer != game.Layer4Type {
				t.Errorf("%s static %d (%q) declares SubtypesOnly outside layer 4", spec.Name, i, st.Label)
			}
			problems, subtypes := subtypesOnlyApply(t, spec.OracleID, spec.Name, st)
			for _, p := range problems {
				t.Errorf("%s static %d (%q) declares SubtypesOnly, but %s", spec.Name, i, st.Label, p)
			}
			if !subtypes {
				t.Errorf("%s static %d (%q) declares SubtypesOnly, but changed no subtype of any sample, so nothing here shows what it does", spec.Name, i, st.Label)
			}
		}
	}
	// Dryad of the Ilysian Grove and the other basic-land-type adders.
	if declared < 5 {
		t.Errorf("%d SubtypesOnly declarations found, want at least 5: the test has lost sight of the catalog", declared)
	}
	if os.Getenv("SUBTYPES_ONLY_CANDIDATES") != "" {
		for _, spec := range effects.All() {
			for i, st := range spec.Static {
				if st.SubtypesOnly || st.SelfOnly || st.Layer != game.Layer4Type {
					continue
				}
				if problems, subtypes := subtypesOnlyApply(t, spec.OracleID, spec.Name, st); len(problems) == 0 && subtypes {
					t.Logf("candidate: %s static %d (%q)", spec.Name, i, st.Label)
				}
			}
		}
	}
}

// The guard above is only as good as what it catches.
func TestAWrongSubtypesOnlyDeclarationIsCaught(t *testing.T) {
	const dryad = "bdbde5d0-f5e4-44da-b27c-b4ad6f374cc9"
	right := game.StaticAbility{Layer: game.Layer4Type, SubtypesOnly: true, Apply: effects.DryadOfTheIlysianGroveGrantAllBasicTypes}
	if p, sub := subtypesOnlyApply(t, dryad, "Dryad of the Ilysian Grove", right); len(p) != 0 || !sub {
		t.Fatalf("the Dryad's own Apply is refused: %v (changed a subtype: %v)", p, sub)
	}
	for name, apply := range map[string]func(*game.Characteristic, *game.Card, *game.Game, *game.Card){
		"Life and Limb's Forest land": func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Types = append(c.Types, "Land")
			c.Subtypes = append(c.Subtypes, "Forest")
		},
		"a type removal": func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			effects.NotACreature(c)
			c.Subtypes = append(c.Subtypes, "Forest")
		},
		"every creature type": func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.AllCreatureTypes = true
		},
		"a snow supertype": func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Supertypes = append(c.Supertypes, "Snow")
			c.Subtypes = append(c.Subtypes, "Forest")
		},
	} {
		st := right
		st.Apply = apply
		if p, _ := subtypesOnlyApply(t, dryad, "Dryad of the Ilysian Grove", st); len(p) == 0 {
			t.Errorf("%s: the declaration was accepted", name)
		}
	}
}
