package testsst

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// subtypes_only_land_types_8817_test.go — #8817. Beside a set counted by
// creature type (Blech, The Destined White Mage's party) the trigger-order
// check reads past a SubtypesOnly static, because such a static gives only
// land types: a basic land type (Dryad of the Ilysian Grove) or another of
// CR 205.3i's (Dune Chanter's Deserts, #10123). No creature type is a land
// type (CR 205.3), so none of them joins such a set. Every declaration in
// the catalog is held to that here: one that gave a creature type would
// hide a real order.
func TestSubtypesOnlyStaticsGiveOnlyLandTypes(t *testing.T) {
	seen := 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if !st.SubtypesOnly || st.Apply == nil {
				continue
			}
			seen++
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Enchantment", spec.OracleID, false)
			source, _ := g.LookupCardForEffect(src)
			for _, s := range subtypesOnlySamples {
				c := s
				c.Types, c.Subtypes, c.Supertypes = slices.Clone(s.Types), slices.Clone(s.Subtypes), slices.Clone(s.Supertypes)
				target := game.Card{Name: "Probe", TypeLine: "Land", Controller: me.ID, Owner: me.ID}
				g.WithWriteLock(func() { st.Apply(&c, &target, g, &source) })
				for _, sub := range c.Subtypes {
					if !slices.Contains(s.Subtypes, sub) && !game.IsLandType(sub) {
						t.Errorf("%s static %d (%q) gives %v the subtype %q", spec.Name, i, st.Label, s.Types, sub)
					}
				}
				for _, sub := range s.Subtypes {
					if !slices.Contains(c.Subtypes, sub) && !game.IsLandType(sub) {
						t.Errorf("%s static %d (%q) takes %q from %v", spec.Name, i, st.Label, sub, s.Types)
					}
				}
			}
		}
	}
	if seen < 5 {
		t.Errorf("%d SubtypesOnly statics: the test has lost sight of the catalog", seen)
	}
}
