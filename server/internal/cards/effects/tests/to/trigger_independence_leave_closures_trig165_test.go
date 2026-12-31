package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_leave_closures_trig165_test.go — #10050's rows
// trig156 left (trig165): "this creature or another … dies" closures read
// their own half through effects.ThisDiedAsCreature, so a source destroyed
// as a noncreature didn't die and doesn't trigger (CR 700.4), and the rows
// declare LeaveWatch.Creature.
func TestSelfOrAnotherDiesClosuresSeeOnlyTheSourceDyingAsACreature(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Totentanz, Swarm Piper", "Headless Rider", "Pashalik Mons", "Voldaren Bloodcaster", "Omnath, Locus of Rage", "Rundvelt Hordemaster", "Avacyn, Angel of Horror"} {
		for _, c := range []struct {
			typeLine string
			want     bool
		}{
			{"Creature — Zombie Goblin Elemental Vampire", true},
			{"Enchantment", false},
		} {
			t.Run(name+"/"+c.typeLine, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				id := effectstest.PushCatalogPermanent(g, me.ID, name, c.typeLine, effectstest.OracleByName(name), false)
				g.WithWriteLock(func() {
					if err := g.DestroyPermanentForEffect(id); err != nil {
						t.Fatal(err)
					}
				})
				fired := len(g.PendingTriggers) > 0 || len(g.StackMeta) > 0 || len(g.PendingChoices) > 0
				if fired != c.want {
					t.Errorf("as %q: triggered %v, want %v", c.typeLine, fired, c.want)
				}
			})
		}
	}
}

// The census rows declared here, beside Demonic Covenant sacrificing
// itself (a noncreature leaving), don't ask.
func TestTrig165DiesRowsBesideANoncreatureLeavingDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Sifter of Skulls", "Blight Mound", "Marchesa, the Black Rose", "Totentanz, Swarm Piper", "Headless Rider", "The Ozolith"} {
		t.Run(name, func(t *testing.T) {
			if why, _, _ := tTrig156Covenant(t, name); why != "" {
				t.Fatalf("asked for an order: %q", why)
			}
		})
	}
}
