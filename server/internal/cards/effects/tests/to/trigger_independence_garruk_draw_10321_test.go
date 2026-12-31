package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_garruk_draw_10321_test.go — #10321 (trig199, seed
// 199101 turn 13, 199107 turns 6 and 7): beside Garruk's Uprising, a batch
// that makes a creature with power 4 or greater asked "Garruk's Uprising
// watches permanents entering the battlefield." Its "draw a card" for
// that creature goes on the stack above the items still waiting, so it is
// read as one more item of the batch (#9791). It was refused only because
// it draws: a draw is a move between two hidden zones, and a draw watcher
// on the board is read after it (#8152), over every item, so a "whenever
// you draw" row still sees it.

// garrukLandfallBatch is Garruk's Uprising, Omnath, Locus of Rage (a 5/5
// Elemental) and Tireless Tracker (a Clue) under the active seat, plus the
// named permanents, and then a Forest played. It returns the first order
// prompt the batch asked, if any, and the library's size before the Forest.
func garrukLandfallBatch(t *testing.T, beside ...[2]string) (*game.Game, *game.Player, *game.PendingChoice, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	pushLandfallCard(t, g, me, "Garruk's Uprising", "Enchantment")
	pushLandfallCard(t, g, me, "Omnath, Locus of Rage", "Legendary Creature — Elemental")
	pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
	for _, b := range beside {
		pushLandfallCard(t, g, me, b[0], b[1])
	}
	for i := 0; i < 5; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	lib := me.Library.Size()
	playAForest(t, g)
	return g, me, effectstest.SettleUntilOrderPrompt(t, g), lib
}

func TestGarruksUprisingDrawForANewFiveFiveDoesNotAsk(t *testing.T) {
	g, me, ch, lib := garrukLandfallBatch(t)
	if ch != nil {
		t.Fatalf("asked beside Garruk's Uprising: %q", ch.TriggerOrderWhy)
	}
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d order prompts while the batch resolved, want 0", orders)
	}
	if n := countTokensNamed(g, me.ID, "Clue"); n != 1 {
		t.Errorf("%d Clues, want 1", n)
	}
	if got := lib - me.Library.Size(); got != 1 {
		t.Errorf("drew %d cards, want 1 (Garruk's Uprising for the 5/5)", got)
	}
}

// A draw watcher the check can't read as items still sees Garruk's draw:
// the batch keeps asking.
func TestGarruksUprisingDrawBesideAnUnreadDrawWatcherStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	if _, _, ch, _ := garrukLandfallBatch(t, [2]string{"Niv-Mizzet, Parun", "Legendary Creature — Dragon Wizard"}); ch == nil {
		t.Fatal("no prompt beside Niv-Mizzet, Parun, want one: its targeted ping for Garruk's draw lands among the batch items")
	}
}
