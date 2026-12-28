package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_champion_counter_9843_test.go — #9843 (trig130's
// audit of token chains). Siege-Gang Commander cast beside Champion of
// Lambholt asked "Champion of Lambholt watches permanents entering the
// battlefield". The Champion's counter for the Commander writes the
// Champion, so #9791's reading of its triggers for the Goblins as batch
// items refused the batch. A +1/+1 counter can't take the Champion away or
// change what it watches, and its blocking static is read by no item, so
// both orders end with four counters and three Goblins. Beside Cathars'
// Crusade, whose counters go on each creature, the order still shows.

// t9843Board puts Champion of Lambholt (and the extra permanents) under
// the active seat, in the given trigger-order mode, and casts Siege-Gang
// Commander. It returns the game, the caster and the Champion.
func t9843Board(t *testing.T, mode game.TriggerOrderMode, extra ...[3]string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.TriggerOrder = mode
	champ := effectstest.PushCatalogPermanent(g, me.ID, "Champion of Lambholt", "Creature — Human Warrior", effectstest.ChampionOfLambholtOracle, false)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], e[2], false)
	}
	effectstest.CastCatalogSpell(t, g, "Siege-Gang Commander", "Creature — Goblin", effectstest.B14SiegeGangCommanderOracle, nil)
	return g, me, champ
}

// t9843Settle resolves everything, answering each order prompt with the
// offered order (reversed when reverse is set, the first prompt only).
// It returns how many prompts it answered.
func t9843Settle(t *testing.T, g *game.Game, reverse bool) (prompts int) {
	t.Helper()
	for i := 0; i < 64 && !effectstest.StackFullyEmpty(g); i++ {
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			order := append([]uuid.UUID(nil), ch.TriggerOrderIDs...)
			if reverse && prompts == 0 {
				for l, r := 0, len(order)-1; l < r; l, r = l+1, r-1 {
					order[l], order[r] = order[r], order[l]
				}
			}
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			prompts++
		}
	}
	if !effectstest.StackFullyEmpty(g) {
		t.Fatal("the stack never settled")
	}
	return prompts
}

func TestSiegeGangBesideChampionOfLambholtDoesNotAsk(t *testing.T) {
	g, me, champ := t9843Board(t, game.TriggerOrderWhenItMatters)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.CounterCount(g, champ, game.CounterPlusOne); got != 4 {
		t.Errorf("Champion of Lambholt has %d counters, want 4 (the Commander and three Goblins)", got)
	}
	if n := effectstest.CountTokensControlled(g, me.ID, "Goblin"); n != 3 {
		t.Errorf("%d Goblin tokens, want 3", n)
	}
}

// The proof that the order can't show: asked every time, both orders of
// the batch end with the same counters and Goblins.
func TestSiegeGangBesideChampionOfLambholtEndsTheSameInBothOrders(t *testing.T) {
	type end struct{ counters, goblins int }
	var ends [2]end
	for i, reverse := range []bool{false, true} {
		g, me, champ := t9843Board(t, game.TriggerOrderAlways)
		if t9843Settle(t, g, reverse) == 0 {
			t.Fatal("no prompt in the always mode")
		}
		ends[i] = end{effectstest.CounterCount(g, champ, game.CounterPlusOne), effectstest.CountTokensControlled(g, me.ID, "Goblin")}
	}
	if ends[0] != ends[1] || ends[0] != (end{4, 3}) {
		t.Errorf("ends %+v and %+v, want {4 3} both", ends[0], ends[1])
	}
}

// Cathars' Crusade puts a counter on each creature: with the Goblins made
// first they get one more, so the order shows and it still asks.
func TestSiegeGangBesideChampionAndCatharsCrusadeStillAsks(t *testing.T) {
	g, _, _ := t9843Board(t, game.TriggerOrderWhenItMatters,
		[3]string{"Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Siege-Gang Commander beside Champion of Lambholt and Cathars' Crusade did not ask")
	}
}
