package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_row_loss_test.go — #10030: an opponent's trigger that damages
// each opponent counts in the life the stack takes from the bot.

const (
	aureliaDrawLabel   = "Aurelia, the Law Above — you draw a card (three or more attackers)"
	aureliaDamageLabel = "Aurelia, the Law Above — 3 damage to each opponent and you gain 3 life (five or more attackers)"
)

// aurelia is Aurelia, the Law Above under seat 1, with both of its
// attack triggers' rows as the catalog declares them.
func aureliaLawAbove(id string) protocol.CardView {
	c := creature(id, 1, "Aurelia, the Law Above", 4, 4)
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: aureliaDrawLabel, Purpose: &protocol.PurposeView{Draws: 1}},
		{Kind: "triggered", Label: aureliaDamageLabel, Purpose: &protocol.PurposeView{DamageEachOpponent: 3, LifeGain: 3}},
	}
	return c
}

func noStackRowLoss() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.StackRowsLoseEachOpponent = false
	return heuristic.NewWithConfig(cfg)
}

// #9987's window in small: the bot at 3 holds Courageous Resolve while
// Aurelia's five-attacker trigger is on the stack. The trigger's 3 kills
// it, so the fateful hour is cast; without the switch the trigger read
// as 0 and the spell kept its ordinary price.
func TestAnEachOpponentTriggerOnTheStackIsALoss(t *testing.T) {
	cr := courageousResolve(cardID(5))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(3), withHand(cr)), newSeat(1, withLife(30)), newSeat(2, withLife(20))},
		withBattlefield(append(plainsBoard(3), aureliaLawAbove(cardID(20)))...), withTurn(6, 1, "declare_attackers"))
	v.StackItems = []protocol.StackItemView{{
		ID: "aurelia", Kind: "triggered", Controller: seatID(1).String(), SourceCardID: cardID(20), Label: aureliaDamageLabel,
	}}
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Courageous Resolve")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || !strings.Contains(why, "a loss on the stack") {
		t.Fatalf("chose %q (%s), want the fateful hour against the trigger", moves[i].Label, why)
	}
	if _, why := decideOn(t, noStackRowLoss(), v, moves...); strings.Contains(why, "a loss on the stack") {
		t.Errorf("without StackRowsLoseEachOpponent the trigger was read: %s", why)
	}
	// The draw trigger beside it takes no life: not a loss.
	v.StackItems[0].Label = aureliaDrawLabel
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "a loss on the stack") {
		t.Errorf("the draw trigger read as a loss: %s", why)
	}
	// At 4 life the 3 does not kill: not yet.
	v.StackItems[0].Label = aureliaDamageLabel
	v.Seats[0].Life = 4
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "a loss on the stack") {
		t.Errorf("at 4 life against 3: %s", why)
	}
	// The bot's own Aurelia's trigger takes nothing from it.
	v.Seats[0].Life = 3
	v.StackItems[0].Controller = seatID(0).String()
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "a loss on the stack") {
		t.Errorf("its own trigger read as a loss: %s", why)
	}
}
