package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_bounty_board_9897_test.go — #9897 (trig132 seeds
// 13600 t13 and 13603 t6): Bounty Board's "each of its controller's
// opponents draws a card and gains 2 life" was a closure, so every death
// batch it was in asked "The game can't yet compare Bounty Board's
// trigger". It now declares the draws and the gains for the opponents of
// the creature's last controller. Beside Zulaport Cutthroat's drain it
// doesn't ask; with an opponent the drain can take out first, it still
// does.

const t9897BountyBoard = "e40c66cf-0a4a-4833-98bf-c685d35b9309"

func TestBountyBoardDeclaresItsSteps(t *testing.T) {
	var kinds []game.FootprintKind
	for _, r := range game.CatalogTriggers(t9897BountyBoard) {
		for _, s := range r.Footprint {
			kinds = append(kinds, s.Kind)
		}
	}
	if len(kinds) != 2 || kinds[0] != game.FootprintLeaverOpponentsDraw || kinds[1] != game.FootprintLeaverOpponentsGainLife {
		t.Fatalf("footprint kinds %v, want the leaver's opponents' draws and gains", kinds)
	}
}

// t9897Board is Bounty Board and Zulaport Cutthroat under me, and a Bear
// of mine with a bounty counter. It kills the Bear and returns the first
// order prompt.
func t9897Board(t *testing.T, oppLife int) (g *game.Game, me *game.Player, opps []*game.Player, life, hands map[*game.Player]int, first *game.PendingChoice) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Bounty Board", "Artifact", t9897BountyBoard, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	effectstest.AddCountersForTest(g, bear, "bounty", 1)
	opps = g.Seats[1:]
	g.Seats[1].Life = oppLife
	life, hands = map[*game.Player]int{}, map[*game.Player]int{}
	for _, p := range g.Seats {
		life[p], hands[p] = p.Life, len(p.Hand.Cards)
	}
	wipe(g, []uuid.UUID{bear}...)
	return g, me, opps, life, hands, effectstest.SettleUntilOrderPrompt(t, g)
}

func TestBountyBoardBesideZulaportDoesNotAsk(t *testing.T) {
	g, me, opps, life, hands, first := t9897Board(t, 20)
	if first != nil {
		t.Fatalf("Bounty Board beside Zulaport Cutthroat asked: %q", first.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, o := range opps {
		if got := o.Life - life[o]; got != 1 {
			t.Errorf("an opponent's life changed by %d, want +1 (gain 2, lose 1)", got)
		}
		if got := len(o.Hand.Cards) - hands[o]; got != 1 {
			t.Errorf("an opponent drew %d, want 1", got)
		}
	}
	if got := me.Life - life[me]; got != 1 {
		t.Errorf("I gained %d, want Zulaport's 1", got)
	}
	if got := len(me.Hand.Cards) - hands[me]; got != 0 {
		t.Errorf("I drew %d, want 0: I am not my own opponent", got)
	}
}

// An opponent at 1 life: Zulaport's drain first takes them out before
// they draw and gain, Bounty Board first leaves them at 2. The batch
// still asks.
func TestBountyBoardBesideALethalDrainStillAsks(t *testing.T) {
	_, _, _, _, _, first := t9897Board(t, 1)
	if first == nil {
		t.Fatal("Bounty Board beside a drain that can take its player out did not ask")
	}
}
