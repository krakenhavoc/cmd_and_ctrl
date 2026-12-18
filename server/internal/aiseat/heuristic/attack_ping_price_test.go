package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_ping_price_test.go pins Config.PriceAttackPings (#6868): Hellrider's
// pings in the price of a swing that kills nobody.

// wideHellriderBoard is A 11007 T7's shape: Hellrider and five 1/1 Goblins,
// each opponent behind one creature that blocks and kills a Goblin, every
// seat far from dead.
func wideHellriderBoard(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{hellrider(cardID(1))}
	moves := []legal.Move{passMove(0)}
	for s := 1; s <= 3; s++ {
		moves = append(moves, attackMove(t, 0, cardID(1), s))
	}
	for i := 0; i < 5; i++ {
		id := cardID(2 + i)
		cards = append(cards, creature(id, 0, "Goblin", 1, 1))
		for s := 1; s <= 3; s++ {
			moves = append(moves, attackMove(t, 0, id, s))
		}
	}
	cards = append(cards,
		creature(cardID(901), 1, "Tatyova", 3, 3),
		creature(cardID(902), 2, "Sheoldred", 4, 5),
		creature(cardID(903), 3, "Syr Konrad", 5, 4))
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[0].Life = 30
	seats[1].Life, seats[2].Life, seats[3].Life = 29, 35, 27
	return newView(seats, withBattlefield(cards...), withTurn(7, 0, "declare_attackers")), moves
}

func TestHellridersPingsSendASwingThatKillsNobody(t *testing.T) {
	v, moves := wideHellriderBoard(t)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); got == "Pass priority" {
		t.Fatalf("decided %q (%s); want the swing sent", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.PriceAttackPings = false })
	if got := chose(t, in, off); got != "Pass priority" {
		t.Fatalf("knob off: decided %q (%s); the test no longer shows #6868", got, off.Reason)
	}
}

// After the attack is declared the pings have been dealt: a lone Goblin's
// attack price is what it was.
func TestPingsAreNotPricedOutsideTheBotsAttack(t *testing.T) {
	v, _ := wideHellriderBoard(t)
	v.Turn.ActiveSeat, v.Turn.PriorityHolder = 1, 1
	v.Turn.Step = "postcombat_main"
	in := input(0, v, passMove(0))
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.PriceAttackPings = false })
	if chose(t, in, on) != chose(t, in, off) {
		t.Errorf("outside its attack the bot chose %q with the price and %q without", chose(t, in, on), chose(t, in, off))
	}
}
