package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_pump_kill_test.go pins #8565's Config.BlockPumpKills
// (block_pump_kill.go) on bot199's audit positions: four seats, the bot
// on 40 with a Forest and Giant Growth, seat 1 attacking it with one
// creature and holding three cards, the bot's 2/2 home.

func noPumpKills(c *heuristic.Config) { c.BlockPumpKills = false }

// pumpKillBlock is the bot's answer at declare blockers: the block of
// atk by its Bear, or "No blocks", with the reason.
func pumpKillBlock(t *testing.T, atk protocol.CardView, mana bool, tweak func(*heuristic.Config)) (bool, string) {
	t.Helper()
	bear := creature(cardID(1), 0, "Bear", 2, 2)
	gg := giantGrowth(cardID(90))
	gg.LegalTargets = &protocol.LegalTargetsView{Cards: []string{bear.InstanceID, atk.InstanceID}}
	forest := land(cardID(91), 0, func(c *protocol.CardView) {
		c.Name = "Forest"
		c.ManaAbilities[0].Produced = "{G}"
		c.Tapped = !mana
	})
	atk.Tapped = true
	atk.AttackingTarget = seatID(0).String()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg), withLife(40)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(forest, atk, bear), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, bear.InstanceID, atk.InstanceID), finishBlocksMove(0))
	d := decideWith(t, in, tweak)
	return d.Index == 0, d.Reason
}

func TestABlockAHeldPumpTurnsIntoAKillIsMade(t *testing.T) {
	for _, atk := range []protocol.CardView{
		creature(cardID(900), 1, "Ogre", 3, 3),
		creature(cardID(900), 1, "Ogre", 4, 4),
	} {
		if blocked, why := pumpKillBlock(t, atk, true, nil); !blocked || !strings.Contains(why, "kills with a pump in hand") {
			t.Errorf("%d/%d: blocked=%v (%s); Giant Growth makes the Bear a 5/5 that kills it and lives", atk.Power, atk.Toughness, blocked, why)
		}
		if blocked, why := pumpKillBlock(t, atk, true, noPumpKills); blocked {
			t.Errorf("%d/%d, switch off: blocked (%s); want the old No blocks", atk.Power, atk.Toughness, why)
		}
	}
}

// Controls: a 6/6 still kills the 5/5, a deathtoucher kills it whatever
// its size, and with the Forest tapped there is no Giant Growth. None is
// a block.
func TestNoPumpKillWhereThePumpDoesNotMakeIt(t *testing.T) {
	for _, tc := range []struct {
		name string
		atk  protocol.CardView
		mana bool
	}{
		{"6/6", creature(cardID(900), 1, "Wurm", 6, 6), true},
		{"3/3 deathtouch", creature(cardID(900), 1, "Assassin", 3, 3, keywords("deathtouch")), true},
		{"3/6 first strike", creature(cardID(900), 1, "Wall Knight", 3, 6, keywords("first strike")), true},
		{"3/3, no mana", creature(cardID(900), 1, "Ogre", 3, 3), false},
	} {
		if blocked, why := pumpKillBlock(t, tc.atk, tc.mana, nil); blocked {
			t.Errorf("%s: blocked (%s); the pump does not make this block a kill", tc.name, why)
		}
	}
}

// One Giant Growth saves one blocker: with the Bear already in front of
// one Ogre and dying there, a second creature's block of the other Ogre
// is not priced on the same card.
func TestOnePumpKillsForOneBlock(t *testing.T) {
	bear := creature(cardID(1), 0, "Bear", 2, 2)
	cub := creature(cardID(2), 0, "Cub", 2, 2)
	o1 := creature(cardID(900), 1, "Ogre", 3, 3, tapped(), attacking(0))
	o2 := creature(cardID(901), 1, "Ogre", 3, 3, tapped(), attacking(0))
	bear.BlockingTarget = o1.InstanceID
	gg := giantGrowth(cardID(90))
	gg.LegalTargets = &protocol.LegalTargetsView{Cards: []string{bear.InstanceID, cub.InstanceID}}
	forest := land(cardID(91), 0, func(c *protocol.CardView) {
		c.Name = "Forest"
		c.ManaAbilities[0].Produced = "{G}"
	})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(gg), withLife(40)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(forest, o1, o2, bear, cub), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, cub.InstanceID, o2.InstanceID), finishBlocksMove(0))
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "kills with a pump in hand") {
		t.Fatalf("priced %q; the one Giant Growth is already the Bear's", d.Reason)
	}
}
