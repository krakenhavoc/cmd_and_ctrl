package testso

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// only_with_counter_static_test.go — #10321. A static that declares
// StaticAbility.OnlyWithCounter is trusted by the trigger-order check
// never to reach a permanent entering the battlefield, which carries no
// counter of that kind unless a replacement gives it one. A wrong
// declaration would let a landfall or creature-entry filter be set aside
// beside a static that does change the entering token, so every
// declaration is held to it here: on each sample, as a land and as a
// nonland creature, AppliesTo is false without the counter and true for
// at least one sample with it.
func TestOnlyWithCounterStaticsNeedTheCounter(t *testing.T) {
	samples := []game.Card{
		{Name: "Probe Forest", TypeLine: "Basic Land — Forest"},
		{Name: "Probe Land", TypeLine: "Land"},
		{Name: "Probe Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		{Name: "Probe Dryad", TypeLine: "Land Creature — Forest Dryad", Power: 1, Toughness: 1},
		{Name: "Probe Servo", TypeLine: "Artifact Creature — Servo", Power: 1, Toughness: 1},
	}
	declared := 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if st.OnlyWithCounter == "" {
				continue
			}
			declared++
			if st.AppliesTo == nil {
				t.Errorf("%s static %d (%q) declares OnlyWithCounter but has no AppliesTo: it applies to everything", spec.Name, i, st.Label)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Legendary Creature — Shapeshifter", spec.OracleID, false)
			source, _ := g.LookupCardForEffect(src)
			reached := false
			for _, s := range samples {
				c := s
				c.Controller, c.Owner = me.ID, me.ID
				var bare, with bool
				g.WithWriteLock(func() {
					bare = st.AppliesTo(&c, g, &source)
					c.Counters = map[string]int{st.OnlyWithCounter: 1}
					with = st.AppliesTo(&c, g, &source)
				})
				if bare {
					t.Errorf("%s static %d (%q) declares OnlyWithCounter %q, but applies to %s with no counter", spec.Name, i, st.Label, st.OnlyWithCounter, s.TypeLine)
				}
				reached = reached || with
			}
			if !reached {
				t.Errorf("%s static %d (%q) declares OnlyWithCounter %q, but applied to no sample with one, so nothing here shows what it reads", spec.Name, i, st.Label, st.OnlyWithCounter)
			}
		}
	}
	// Omo, Queen of Vesuva's two and Bagel Valley's two.
	if declared < 4 {
		t.Errorf("%d OnlyWithCounter declarations found, want at least 4: the test has lost sight of the catalog", declared)
	}
}
