package testsi

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A Treasure is sacrificed as part of the cost of its mana ability, so the
// token has ceased to exist when its colour is named. It was still tapped for
// mana: Kinnan, Bonder Prodigy's "whenever you tap a nonland permanent for
// mana" and Roxanne, Starfall Savant's "whenever you tap an artifact token for
// mana" add their one, as they do for a colour named with the activation.
func TestATreasureTappedForManaIsSeenAfterItsColorIsPicked(t *testing.T) {
	for name, line := range map[string]string{
		"Kinnan, Bonder Prodigy":   "Legendary Creature — Human Druid",
		"Roxanne, Starfall Savant": "Legendary Creature — Cat Druid",
	} {
		for _, upfront := range []bool{false, true} {
			t.Run(name+map[bool]string{false: " picks after", true: " names it first"}[upfront], func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
					InstanceID: uuid.New(), Name: name, TypeLine: line, OracleID: effectstest.OracleByName(name),
					Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
				})
				treasure := effectstest.PushTreasure(g, me)
				effectstest.Settle(t, g)

				var params game.ManaAbilityParams
				if upfront {
					params.Colors = []string{"R"}
				}
				if err := g.ActivateManaAbility(me.ID, treasure, 0, params); err != nil {
					t.Fatalf("ActivateManaAbility: %v", err)
				}
				if !upfront {
					pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
					if pick == nil {
						t.Fatal("the Treasure asked for no colour")
					}
					if err := g.ResolveManaChoice(pick.ID, me.ID, "R"); err != nil {
						t.Fatalf("ResolveManaChoice: %v", err)
					}
				}
				if got := effectstest.SortedPool(me); !slices.Equal(got, []string{"R", "R"}) {
					t.Errorf("pool = %v, want the Treasure's {R} and one more", got)
				}
			})
		}
	}
}
