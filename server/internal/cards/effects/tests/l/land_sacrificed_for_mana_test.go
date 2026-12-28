package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A land sacrificed by the mana ability that taps it (Crystal Vein's "{T},
// Sacrifice this land: Add {C}{C}") was tapped for mana. Burning Earth's
// 2013-07-01 ruling: "To tap a land for mana is to activate one of that
// land's mana abilities that has {T} in its activation cost and produces mana
// as it resolves."

// sacrificedVeinBoard is an opponent's Crystal Vein and untapped Wastes with
// each of `watchers` under the active player, the Vein then sacrificed for
// mana and every trigger resolved.
func sacrificedVeinBoard(t *testing.T, watchers ...string) (g *game.Game, opp *game.Player, wastes uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp = effectstest.OpponentOf(g)
	push := func(owner uuid.UUID, name, line string) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: line, OracleID: effectstest.OracleByName(name),
			Owner: owner, Controller: owner,
		})
	}
	for _, w := range watchers {
		owner := me.ID
		if w == "Prismatic Omen" {
			owner = opp.ID
		}
		push(owner, w, "Enchantment")
	}
	vein := push(opp.ID, "Crystal Vein", "Land")
	wastes = effectstest.SeedLand(g, opp.ID, "Wastes", "Basic Land", effectstest.OracleByName("Wastes"))
	effectstest.Settle(t, g)

	idx := -1
	for i, ab := range game.CatalogManaAbilities(effectstest.OracleByName("Crystal Vein")) {
		if ab.Produced == "{C}{C}" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("Crystal Vein has no {C}{C} ability")
	}
	if err := g.ActivateManaAbility(opp.ID, vein, idx, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if g.Battlefield.Contains(vein) {
		t.Fatal("Crystal Vein was not sacrificed")
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, opp, wastes
}

func TestALandSacrificedForManaWasTappedForMana(t *testing.T) {
	// Prismatic Omen makes the Vein an Island, which it no longer is in the
	// graveyard: Scald reads the land as it was tapped.
	for _, watchers := range [][]string{{"Manabarbs"}, {"Burning Earth"}, {"Scald", "Prismatic Omen"}} {
		t.Run(watchers[0], func(t *testing.T) {
			_, opp, _ := sacrificedVeinBoard(t, watchers...)
			if opp.Life != 39 {
				t.Errorf("life = %d, want 39: %s deals 1 damage to the player who tapped the land", opp.Life, watchers[0])
			}
		})
	}
	for _, watcher := range []string{"War's Toll", "Mana Web"} {
		t.Run(watcher, func(t *testing.T) {
			g, _, wastes := sacrificedVeinBoard(t, watcher)
			if c := effectstest.LayeredCard(t, g, wastes); !c.Tapped {
				t.Errorf("%s left that player's other land untapped", watcher)
			}
		})
	}
}
