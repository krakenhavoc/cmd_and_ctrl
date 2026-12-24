package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_amps_test.go — #7841: Bloodletter of Aclazotz doubles the life
// opponents lose during its controller's turn, declared as a ×2 damage
// bonus with OpponentsLifeOnOwnTurn.

func bloodletter(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Bloodletter of Aclazotz", 2, 4, keywords("flying"))
	c.ManaCost = "{1}{B}{B}{B}"
	c.Colors = []string{"B"}
	c.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2, OpponentsLifeOnOwnTurn: true}}
	return c
}

// Three Vampires into an empty board at 6: 3 damage alone, 6 lost with
// Bloodletter cast first in the bot's own main phase.
func TestBloodletterBeforeTheSwingIsTheKill(t *testing.T) {
	bl := bloodletter(cardID(1), 0)
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	board := append(swamps(5, 40), creature(cardID(20), 0, "Vampire", 1, 1), creature(cardID(21), 0, "Vampire", 1, 1), creature(cardID(22), 0, "Vampire", 1, 1))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bl, bear)), newSeat(1, withLife(6)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast Grizzly Bears"),
		castMove(t, 0, cardID(1), "Cast Bloodletter of Aclazotz"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "lethal line") {
		t.Fatalf("cast %q (%s), want Bloodletter for the kill", moves[i].Label, why)
	}
	cfg := heuristic.DefaultConfig()
	cfg.OwnTurnLifeDoublers = false
	if _, why := decideOn(t, heuristic.NewWithConfig(cfg), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("OwnTurnLifeDoublers off still saw the kill: %s", why)
	}
	// At 7 the doubled 3 is short: no kill to see.
	v.Seats[1].Life = 7
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("3 doubled is 6, not 7: %s", why)
	}
}
