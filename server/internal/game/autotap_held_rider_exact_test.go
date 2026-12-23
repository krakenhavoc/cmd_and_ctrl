package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_rider_exact_test.go — #7366 (the owner's decision of
// 2026-12-23): a source held back for its spend rider (Path of Ancestry's
// scry, wasted on an artifact) pays a cost exactly rather than let Sol
// Ring float a mana. Seed 88603 r8 as filed: Cliffhaven Kitesail {1} from
// Sol Ring, Path of Ancestry and two Treasures.
func TestAutoTapPaysWithAHeldRiderRatherThanFloat(t *testing.T) {
	withTwinTrigger()
	for _, c := range []struct {
		name, spell, typeLine, cost string
		mountain                    bool
		wantTapped                  []string
	}{
		{"it pays {1} exactly", "Kitesail", "Artifact", "{1}", false, []string{"Path"}},
		{"an ordinary land pays first", "Kitesail", "Artifact", "{1}", true, []string{"Mountain"}},
		{"nothing floats, so it stays held back", "Kitesail", "Artifact", "{2}", false, []string{"Sol Ring"}},
		{"its rider fires, so it pays first", "Twin", "Creature — Bear", "{1}", true, []string{"Path"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := newActiveGame(t)
			advanceTo(t, g, StepPrecombatMain)
			me := g.Seats[0]
			ids := map[string]uuid.UUID{
				"Sol Ring": pushIntrinsicPermanent(g, me, "Sol Ring", "Artifact", []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}"}}, nil),
				"Path": pushIntrinsicPermanent(g, me, "Path", "Land",
					[]ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", SpendRiders: []ManaSpendRider{twinRider()}}}, nil),
				"Treasure": pushIntrinsicPermanent(g, me, "Treasure", "Token Artifact — Treasure",
					[]ManaAbilityShape{{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}"}}, nil),
			}
			if c.mountain {
				ids["Mountain"] = pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
			}
			card := NewCard(c.spell, me.ID)
			card.TypeLine, card.ManaCost, card.Controller = c.typeLine, c.cost, me.ID
			me.Hand.PushTop(card)
			if err := g.CastSpell(me.ID, card.InstanceID, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			want := map[string]bool{}
			for _, n := range c.wantTapped {
				want[n] = true
			}
			for n, id := range ids {
				if n == "Treasure" {
					if tappedOnBattlefield(t, g, id) {
						t.Error("the Treasure was tapped")
					}
					continue
				}
				if got := tappedOnBattlefield(t, g, id); got != want[n] {
					t.Errorf("%s tapped = %v, want %v", n, got, want[n])
				}
			}
		})
	}
}
