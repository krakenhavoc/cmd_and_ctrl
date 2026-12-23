package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// low_life_picks_test.go pins Config.LowLifePicks (#7500) on
// judged-76e76d36-1566-s3's window: a tap-and-stun trigger at low life,
// with Vein Ripper on one opponent's board and a 3/4 flier on the board of
// the one that attacks next.

func veinRipper(id string, seat int) protocol.CardView {
	c := creature(id, seat, "Vein Ripper", 6, 5, keywords("flying"))
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Ward, sacrifice a creature"},
		{Kind: "triggered", Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 2,
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 2}}}},
	}
	return c
}

// lowLifeStun is what the bot, seat 0 at life, stuns. The first card is in
// the next opponent's seat.
func lowLifeStun(t *testing.T, on bool, life int, foes ...protocol.CardView) string {
	t.Helper()
	const key = "b1d2|triggered|0|Stunner — tap target creature an opponent controls and put a stun counter on it|step0"
	src := creature(cardID(1), 0, "Stunner", 2, 2)
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Tap target creature an opponent controls and put a stun counter on it"}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(8, 0, "precombat_main"),
		withBattlefield(append([]protocol.CardView{src, creature(cardID(2), 0, "Ingenious Leonin", 4, 4)}, foes...)...),
		withChoice(protocol.PendingChoiceView{ID: "stun", Kind: "pick_target", Chooser: seatID(0).String(), Source: cardID(1),
			Reason: "target creature an opponent controls", SharedTargetKey: key, PickTarget: &protocol.LegalTargetsView{}}))
	in := input(0, v)
	for _, c := range foes {
		in.Moves = append(in.Moves, choiceMove(t, 0, "stun", c.Name, map[string]any{"target": cardTarget(c.InstanceID)}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.LowLifePicks = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v life=%d: %s", on, life, d.Reason)
	return chose(t, in, d)
}

func TestALowLifeStunStopsTheNextLethalAttack(t *testing.T) {
	guardian := creature(cardID(10), 1, "Memory Guardian", 3, 4, keywords("flying"))
	ripper := veinRipper(cardID(11), 2)
	if got := lowLifeStun(t, true, 2, guardian, ripper); got != "Memory Guardian" {
		t.Errorf("stunned %q at 2 life, want the flier that attacks next", got)
	}
	if got := lowLifeStun(t, false, 2, guardian, ripper); got != "Vein Ripper" {
		t.Errorf("switch off: stunned %q; the test no longer shows the difference", got)
	}
	// Away from low life nothing changes.
	if on, off := lowLifeStun(t, true, 30, guardian, ripper), lowLifeStun(t, false, 30, guardian, ripper); on != off {
		t.Errorf("at 30 life the switch changed the pick from %q to %q", off, on)
	}
}

// The ward alone: a ground creature the bot can block is no lethal attack,
// but paying the Ripper's ward at 2 life still kills the bot.
func TestALowLifePickLeavesAWardThatDrains(t *testing.T) {
	bear := creature(cardID(10), 1, "Bear", 2, 2)
	if got := lowLifeStun(t, true, 2, bear, veinRipper(cardID(11), 2)); got != "Bear" {
		t.Errorf("stunned %q at 2 life, want the creature with no ward", got)
	}
	// Without the ward the Ripper is the pick.
	ripper := veinRipper(cardID(11), 2)
	ripper.AbilityRows = ripper.AbilityRows[1:]
	if got := lowLifeStun(t, true, 2, bear, ripper); got != "Vein Ripper" {
		t.Errorf("stunned %q, want the 6/5 flier when it has no ward", got)
	}
}

// The next opponent's flier is the pick over a later one's bigger flier.
func TestALowLifeStunReadsTurnOrder(t *testing.T) {
	next := creature(cardID(10), 1, "Drake", 3, 3, keywords("flying"))
	later := creature(cardID(11), 2, "Dragon", 6, 6, keywords("flying"))
	if got := lowLifeStun(t, true, 3, next, later); got != "Drake" {
		t.Errorf("stunned %q, want the flier that kills the bot first", got)
	}
}
