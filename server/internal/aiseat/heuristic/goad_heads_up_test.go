package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_heads_up_test.go is bot132's Config.HeadsUpGoadNeedsHold: with the
// bot the only opponent left, a goad sends the creature's attack at the
// bot, so it is worth nothing on one the bot can't hold.

// headsUpGoad is seat 0 after its own attacks with Laurine and a
// Mercenary to sacrifice, and seat 1's creature of the given size. Only
// seat 1 is left unless four is set.
func headsUpGoad(t *testing.T, power, toughness int, four bool) aiseat.Input {
	t.Helper()
	l, m := laurine(cardID(1)), mercenary(cardID(2))
	foe := creature(cardID(3), 1, "Giggling Skitterspike", power, toughness, func(c *protocol.CardView) {
		c.TypeLine = "Artifact Creature — Monkey"
	})
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	if !four {
		for i := 2; i < 4; i++ {
			seats[i].Eliminated, seats[i].Life = true, 0
		}
	}
	v := newView(seats, withBattlefield(l, m, foe, land(cardID(700), 0), land(cardID(701), 0)), withTurn(9, 0, "combat_damage"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), tapMove(t, l.InstanceID, m.InstanceID, foe.InstanceID, "goad Skitterspike"))
}

func noHeadsUpHold(c *heuristic.Config) { c.HeadsUpGoadNeedsHold = false }

// A 10/10 that Laurine can't hold comes at the bot: the goad is priced
// below passing. Off, it kept the tap share, above passing, as Laurine's
// Sol Ring goad of Giggling Skitterspike did in seed 1320100 game 2.
func TestAHeadsUpGoadOfAnAttackTheBotCantHoldIsPassed(t *testing.T) {
	in := headsUpGoad(t, 10, 10, false)
	on := rankValue(t, heuristic.New(), in, "goad Skitterspike")
	off := rankValue(t, withConfig(noHeadsUpHold), in, "goad Skitterspike")
	if on >= 0 || off <= 0 {
		t.Errorf("heads-up at a 10/10: %.2f with the switch, %.2f without; want below passing, and above it off (the test no longer shows the difference)", on, off)
	}
}

// Guard: with another opponent for it to attack, the same goad keeps its
// price.
func TestAGoadWithAnotherOpponentLeftKeepsItsPrice(t *testing.T) {
	in := headsUpGoad(t, 7, 7, true)
	on := rankValue(t, heuristic.New(), in, "goad Skitterspike")
	off := rankValue(t, withConfig(noHeadsUpHold), in, "goad Skitterspike")
	if on != off {
		t.Errorf("four seats: %.2f with the switch, %.2f without; want the same", on, off)
	}
}

// Guard: heads-up, a creature Laurine blocks and kills is still worth
// sending into her.
func TestAHeadsUpGoadIntoAHolderKeepsItsPrice(t *testing.T) {
	in := headsUpGoad(t, 1, 1, false)
	on := rankValue(t, heuristic.New(), in, "goad Skitterspike")
	off := rankValue(t, withConfig(noHeadsUpHold), in, "goad Skitterspike")
	if on != off {
		t.Errorf("heads-up at a 1/1: %.2f with the switch, %.2f without; want the same", on, off)
	}
}

// Heads-up, Disrupt Decorum at creatures the bot can't hold sends them all
// at it: no more than the flat price, so the creature wins. Off, the tap
// shares cast it.
func TestAHeadsUpMassGoadOfAttacksTheBotCantHoldIsNotCast(t *testing.T) {
	v := decorumView(2, 40,
		creature(cardID(60), 1, "Ogre", 4, 4), creature(cardID(61), 1, "Troll", 5, 5), creature(cardID(62), 1, "Giant", 6, 6))
	moves := decorumMoves(t)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 {
		t.Errorf("heads-up: cast Disrupt Decorum (%s) at three creatures the bot can't hold", why)
	}
	cfg := heuristic.DefaultConfig()
	noHeadsUpHold(&cfg)
	if i, why := decideOn(t, heuristic.NewWithConfig(cfg), v, moves...); i != 2 {
		t.Errorf("switch off: chose %q (%s), want Disrupt Decorum as before (the test no longer shows the difference)", moves[i].Label, why)
	}
}
