package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// minus_counter_combat_batch_test.go — "whenever (you put) one or more -1/-1
// counters (are put) on a creature" when two creatures with wither damage one
// creature in the same combat damage step: one placement, so one trigger.
func TestTwoWitherBlockersMakeOneMinusCounterPlacement(t *testing.T) {
	for _, tc := range []struct {
		name string
		// result is how many times the card did its thing.
		result func(g *game.Game, me *game.Player, before [2]int) int
	}{
		{"Hapatra, Vizier of Poisons", func(g *game.Game, me *game.Player, _ [2]int) int {
			n := 0
			for _, c := range g.Battlefield.Cards {
				if c.IsToken() && c.Name == "Snake" && c.Controller == me.ID {
					n++
				}
			}
			return n
		}},
		{"Obelisk Spider", func(_ *game.Game, me *game.Player, before [2]int) int { return me.Life - before[0] }},
		{"Wickersmith's Tools", func(g *game.Game, _ *game.Player, _ [2]int) int {
			for _, c := range g.Battlefield.Cards {
				if c.Name == "Wickersmith's Tools" {
					return c.Counters[game.CounterCharge]
				}
			}
			return -1
		}},
		{"Auntie Ool, Cursewretch", func(g *game.Game, _ *game.Player, before [2]int) int { return before[1] - g.Seats[0].Life }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			attacker, me := g.Seats[0], g.Seats[1]
			effectstest.PushCatalogPermanent(g, me.ID, tc.name, "Legendary Creature — Test", effectstest.SpecNamed(t, tc.name).OracleID, false)
			giant := effectstest.B12Creature(g, attacker.ID, "Giant", "Creature — Giant", 0, 9)
			blocks := map[uuid.UUID]uuid.UUID{}
			for range 2 {
				id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
					InstanceID: uuid.New(), Name: "Witherer", TypeLine: "Creature — Elf",
					Power: 2, Toughness: 4, Owner: me.ID, Controller: me.ID, Keywords: []string{"wither"},
				})
				blocks[id] = giant
			}
			before := [2]int{me.Life, attacker.Life}
			effectstest.Pr7bAttack(t, g, me.ID, giant)
			effectstest.Pr7bBlock(t, g, blocks)
			effectstest.Pr7bDamageStep(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.B12Counter(t, g, giant, game.CounterMinusOne); got != 4 {
				t.Fatalf("the Giant has %d -1/-1 counters, want 4", got)
			}
			if got := tc.result(g, me, before); got != 1 {
				t.Errorf("triggered %d times, want once: the counters are put on it at the same time", got)
			}
		})
	}
}

// Two placements one resolution makes on the same creature in turn are still
// two triggers: only combat damage's counters are put together.
func TestTwoMinusCounterPlacementsInOneResolutionAreTwoTriggers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Obelisk Spider", "Creature — Spider", effectstest.SpecNamed(t, "Obelisk Spider").OracleID, false)
	ox := effectstest.B12Creature(g, me.ID, "Ox", "Creature — Ox", 4, 4)
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventResolve, Actor: me.ID})
		_ = g.AddCounterByForEffect(me.ID, ox, game.CounterMinusOne, 1)
		_ = g.AddCounterByForEffect(me.ID, ox, game.CounterMinusOne, 1)
	})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Life - life; got != 2 {
		t.Errorf("gained %d life, want 2: one for each placement", got)
	}
}
