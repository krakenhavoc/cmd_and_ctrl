package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_punisher_test.go pins #6922: the attacker that sets off an
// opponent's Aurelia, the Law Above.

// aurelia is Aurelia, the Law Above under seat `controller`, with both
// rows as the catalog declares them.
func aurelia(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Aurelia, the Law Above", 4, 4, keywords("flying", "vigilance", "haste"))
	c.TypeLine = "Legendary Creature — Angel"
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "you draw a card (three or more attackers)",
			Purpose: &protocol.PurposeView{Fires: "player_attacks", AttackersAtLeast: 3, Draws: 1}},
		{Kind: "triggered", Label: "3 damage to each opponent and you gain 3 life (five or more attackers)",
			Purpose: &protocol.PurposeView{Fires: "player_attacks", AttackersAtLeast: 5, DamageEachOpponent: 3, LifeGain: 3}},
	}
	return c
}

func noAttackPunishers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.AttackPunishers = false
	return heuristic.NewWithConfig(cfg)
}

// TestNoFifthAttackerIntoAureliaAtTwoLife is B-13026-sw R7's shape: the
// bot at 2 life, four 1/1s already attacking seat 1, a fifth to send.
// Aurelia's trigger would deal the bot 3 and kill it; the back-out sends
// the fifth, as the issue recorded.
func TestNoFifthAttackerIntoAureliaAtTwoLife(t *testing.T) {
	board := []protocol.CardView{aurelia(cardID(30), 2)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(10+i), 0, "Human", 1, 1, attacking(1), tapped()))
	}
	fifth := creature(cardID(20), 0, "Human", 1, 1)
	board = append(board, fifth)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(2)), newSeat(1, withLife(29)), newSeat(2, withLife(43))},
		withBattlefield(board...), withTurn(7, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), attackMove(t, 0, fifth.InstanceID, 1)}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("at 2 life the bot sent the fifth attacker into Aurelia (%s)", why)
	}
	if i, why := decideOn(t, noAttackPunishers(), v, moves...); i != 1 {
		t.Errorf("back-out: the bot passed (%s); want the fifth attacker sent, as before", why)
	}
}

// TestFifthAttackerWhenAureliaCostsLittle: at 30 life the 3 damage is a
// price, not a death; a 6/6 that walks into an empty seat is worth it.
func TestFifthAttackerWhenAureliaCostsLittle(t *testing.T) {
	board := []protocol.CardView{aurelia(cardID(30), 2)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(10+i), 0, "Human", 1, 1, attacking(1), tapped()))
	}
	big := creature(cardID(20), 0, "Wurm", 6, 6)
	board = append(board, big)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(29)), newSeat(2, withLife(43))},
		withBattlefield(board...), withTurn(7, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), attackMove(t, 0, big.InstanceID, 1)}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("at 30 life the bot kept a free 6/6 home for Aurelia's 3 (%s)", why)
	}
}

// TestAureliaOfMyOwnIsNoPunisher: the bot's own Aurelia hurts its
// opponents; the gate reads only opponents' rows.
func TestAureliaOfMyOwnIsNoPunisher(t *testing.T) {
	board := []protocol.CardView{aurelia(cardID(30), 0)}
	for i := 0; i < 4; i++ {
		board = append(board, creature(cardID(10+i), 0, "Human", 1, 1, attacking(1), tapped()))
	}
	fifth := creature(cardID(20), 0, "Human", 1, 1)
	board = append(board, fifth)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(2)), newSeat(1, withLife(29))},
		withBattlefield(board...), withTurn(7, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0), attackMove(t, 0, fifth.InstanceID, 1)}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("the bot held back from its own Aurelia (%s)", why)
	}
}
