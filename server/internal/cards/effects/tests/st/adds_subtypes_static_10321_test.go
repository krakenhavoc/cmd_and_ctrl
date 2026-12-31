package testsst

import (
	"fmt"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// adds_subtypes_static_10321_test.go — #10321. A layer-4 static that
// declares StaticAbility.AddsSubtypes (Gourmand's Talent's Foods,
// Gemcutter Buccaneer's Equipment, Earl of Squirrel's Squirrels) is
// trusted by the trigger-order check never to make an entering token a
// land or a creature, so a landfall row beside two Inklings is set aside.
// A wrong declaration would hide a real order, so every one in the
// catalog is held to it: applied to a creature token, an artifact token,
// an artifact creature token, a land and a legendary enchantment, it
// changes no card type, supertype or the all-creature-types bit, takes
// no subtype away, and adds only what it lists.

var addsSubtypesSamples = []game.Characteristic{
	{Types: []string{"Creature"}, Subtypes: []string{"Saproling"}, Power: 1, Toughness: 1},
	{Types: []string{"Artifact"}, Subtypes: []string{"Treasure"}},
	{Types: []string{"Artifact"}, Subtypes: []string{"Blood"}},
	{Types: []string{"Artifact", "Creature"}, Subtypes: []string{"Thopter"}, Power: 1, Toughness: 1},
	{Types: []string{"Land"}, Subtypes: []string{"Forest"}, Supertypes: []string{"Basic"}},
	{Types: []string{"Enchantment"}, Supertypes: []string{"Legendary"}},
}

// addsSubtypesApply applies st to a copy of each sample and reports what
// breaks the declaration, and whether it added a subtype to any sample.
func addsSubtypesApply(t *testing.T, oracle, name string, st game.StaticAbility) (problems []string, added bool) {
	t.Helper()
	if st.Apply == nil {
		return []string{"it has no Apply"}, false
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := effectstest.PushCatalogPermanent(g, me.ID, name, "Enchantment", oracle, false)
	source, _ := g.LookupCardForEffect(src)
	for _, s := range addsSubtypesSamples {
		c := s
		c.Types, c.Subtypes, c.Supertypes = slices.Clone(s.Types), slices.Clone(s.Subtypes), slices.Clone(s.Supertypes)
		target := game.Card{Name: "Probe", TypeLine: "Token", Controller: me.ID, Owner: me.ID}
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
		for _, sub := range s.Subtypes {
			if !slices.Contains(c.Subtypes, sub) {
				problems = append(problems, fmt.Sprintf("it takes %q from %v", sub, s.Types))
			}
		}
		for _, sub := range c.Subtypes {
			if slices.Contains(s.Subtypes, sub) {
				continue
			}
			added = true
			if !slices.Contains(st.AddsSubtypes, sub) {
				problems = append(problems, fmt.Sprintf("it gives %v the subtype %q, which it doesn't list", s.Types, sub))
			}
		}
	}
	return problems, added
}

func TestAddsSubtypesStaticsAddOnlyTheirSubtypes(t *testing.T) {
	declared := map[string]bool{}
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if len(st.AddsSubtypes) == 0 {
				continue
			}
			declared[spec.Name] = true
			if st.Layer != game.Layer4Type {
				t.Errorf("%s static %d (%q) declares AddsSubtypes outside layer 4", spec.Name, i, st.Label)
			}
			problems, added := addsSubtypesApply(t, spec.OracleID, spec.Name, st)
			for _, p := range problems {
				t.Errorf("%s static %d (%q) declares AddsSubtypes %v, but %s", spec.Name, i, st.Label, st.AddsSubtypes, p)
			}
			if !added {
				t.Errorf("%s static %d (%q) declares AddsSubtypes, but added no subtype to any sample, so nothing here shows what it does", spec.Name, i, st.Label)
			}
		}
	}
	for _, name := range []string{"Gourmand's Talent", "Gemcutter Buccaneer", "Arterial Alchemy", "Earl of Squirrel"} {
		if !declared[name] {
			t.Errorf("%s declares no AddsSubtypes static: the test has lost sight of the catalog", name)
		}
	}
}

// The guard above is only as good as what it catches.
func TestAWrongAddsSubtypesDeclarationIsCaught(t *testing.T) {
	for _, c := range []struct {
		name  string
		apply func(c *game.Characteristic)
		lists []string
	}{
		{"a card type", func(c *game.Characteristic) { c.Types = append(c.Types, "Land") }, []string{"Food"}},
		{"an unlisted subtype", func(c *game.Characteristic) { c.Subtypes = append(c.Subtypes, "Clue") }, []string{"Food"}},
		{"a subtype taken", func(c *game.Characteristic) { c.Subtypes = append(c.Subtypes[:0:0], "Food") }, []string{"Food"}},
		{"every creature type", func(c *game.Characteristic) { c.AllCreatureTypes = true }, []string{"Food"}},
	} {
		st := game.StaticAbility{Layer: game.Layer4Type, AddsSubtypes: c.lists, Apply: func(ch *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) { c.apply(ch) }}
		if problems, _ := addsSubtypesApply(t, "e802bf11-d3c7-4aad-8e85-99b39ff50d70", "Gourmand's Talent", st); len(problems) == 0 {
			t.Errorf("%s: a wrong AddsSubtypes declaration passed", c.name)
		}
	}
}
