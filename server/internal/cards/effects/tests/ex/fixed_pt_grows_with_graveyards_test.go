package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8848: every static that declares GrowsWithGraveyards applies to its own
// source alone, sees no permanent come or go and no counter, tap, life total
// or turn, and never lowers power or toughness as cards of each type are
// added to the graveyards one at a time.
func TestGrowsWithGraveyardsStaticsOnlyGrow(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if !st.GrowsWithGraveyards {
				continue
			}
			declared++
			if st.Layer != game.Layer7PT || st.AppliesTo == nil || st.Apply == nil || st.RemovesAbilities {
				t.Errorf("%s static %d is not a plain layer-7 static", spec.Name, i)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			src := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Creature — Human Warrior", spec.OracleID, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Probe Bear", "Creature — Bear", "", false)
			read := func() (out [2]int) {
				g.WithWriteLock(func() {
					held := effectstest.CardByID(g, src)
					source := &held
					for n := range g.Battlefield.Cards {
						c := &g.Battlefield.Cards[n]
						if !st.AppliesTo(c, g, source) {
							continue
						}
						if c.InstanceID != src {
							t.Errorf("%s static %d applies to %s", spec.Name, i, c.Name)
							continue
						}
						ch := game.Characteristic{Power: 1, Toughness: 1}
						st.Apply(&ch, c, g, source)
						out = [2]int{ch.Power, ch.Toughness}
					}
				})
				if out == ([2]int{}) {
					out = [2]int{1, 1}
				}
				return out
			}
			unseen := func(when string) {
				before := read()
				effectstest.PushCatalogPermanent(g, me.ID, "Probe Relic", "Artifact", "", false)
				effectstest.PushCatalogPermanent(g, opp.ID, "Probe Shrine", "Enchantment", "", false)
				effectstest.PushLands(g, me.ID, 2)
				if got := read(); got != before {
					t.Errorf("%s static %d, %s: more permanents change %v to %v", spec.Name, i, when, before, got)
				}
				for what, change := range ptProbeChanges {
					if what == "cards drawn and put into graveyards" {
						continue
					}
					g.WithWriteLock(func() { change(g, me, opp) })
					if got := read(); got != before {
						t.Errorf("%s static %d, %s: with %s it gives %v, before %v", spec.Name, i, when, what, got, before)
					}
				}
			}
			unseen("with empty graveyards")
			last, first := read(), read()
			for _, line := range []string{"Creature — Bear", "Instant", "Sorcery", "Artifact", "Enchantment", "Basic Land — Forest", "Legendary Planeswalker — Jace", "Creature — Bear"} {
				for _, p := range []*game.Player{me, opp} {
					p.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Probe " + line, TypeLine: line, Owner: p.ID, Controller: p.ID})
					now := read()
					if now[0] < last[0] || now[1] < last[1] {
						t.Errorf("%s static %d: a %s card lowers %v to %v", spec.Name, i, line, last, now)
					}
					last = now
				}
			}
			if last == first {
				t.Errorf("%s static %d never grew: the probe proves nothing", spec.Name, i)
			}
			unseen("with full graveyards")
		}
	}
	if declared < 1 {
		t.Error("no declaration found: the test has lost sight of Grim Flayer")
	}
}
