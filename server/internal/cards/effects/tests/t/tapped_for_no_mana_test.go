package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gaea's Cradle with no creatures makes no mana, so it was not tapped for
// mana. Burning Earth's 2013-07-01 ruling: "To tap a land for mana is to
// activate one of that land's mana abilities that has {T} in its activation
// cost and produces mana as it resolves."
func TestALandThatMadeNoManaWasNotTappedForMana(t *testing.T) {
	for _, watcher := range []string{"Manabarbs", "Burning Earth"} {
		for _, creature := range []bool{false, true} {
			t.Run(watcher+map[bool]string{false: " no creatures", true: " one creature"}[creature], func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				effectstest.AdvanceToMain(t, g)
				me := g.Seats[g.Turn.ActiveSeat]
				push := func(name, line string) uuid.UUID {
					return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
						InstanceID: uuid.New(), Name: name, TypeLine: line, OracleID: effectstest.OracleByName(name),
						Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
					})
				}
				push(watcher, "Enchantment")
				cradle := push("Gaea's Cradle", "Legendary Land")
				want := 40
				if creature {
					push("Llanowar Elves", "Creature — Elf Druid")
					want = 39
				}
				effectstest.Settle(t, g)

				effectstest.TapForMana(t, g, me.ID, cradle)
				effectstest.PassPriorityAroundTable(t, g)
				if me.Life != want {
					t.Errorf("life = %d, want %d", me.Life, want)
				}
			})
		}
	}
}

// Treasure Nabber's "taps an artifact for mana" is the same reading: an
// Everflowing Chalice with no charge counters makes nothing.
func TestTreasureNabberIgnoresAnArtifactThatMadeNoMana(t *testing.T) {
	for _, counters := range []int{0, 1} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		opp := g.Seats[g.Turn.ActiveSeat]
		me := effectstest.OpponentOf(g)
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Treasure Nabber", TypeLine: "Creature — Goblin Rogue",
			OracleID: effectstest.OracleByName("Treasure Nabber"), Power: 3, Toughness: 2, Owner: me.ID, Controller: me.ID,
		})
		chalice := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Everflowing Chalice", TypeLine: "Artifact",
			OracleID: effectstest.OracleByName("Everflowing Chalice"), Owner: opp.ID, Controller: opp.ID,
			Counters: map[string]int{"charge": counters},
		})
		effectstest.Settle(t, g)
		effectstest.TapForMana(t, g, opp.ID, chalice)
		effectstest.PassPriorityAroundTable(t, g)
		if got, want := effectstest.LayeredCard(t, g, chalice).Controller == me.ID, counters > 0; got != want {
			t.Errorf("with %d counters: Nabber took the Chalice = %v, want %v", counters, got, want)
		}
	}
}
