package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_bullets_test.go pins Config.CounterBulletIsGift (#7347): a
// modal "+1/+1 counter on target creature" bullet is a gift at an
// opponent's creature, not removal.

func commandOfDromoka(id string) protocol.CardView {
	c := spell(id, 0, "Dromoka's Command", "{G}{W}")
	c.TypeLine = "Instant"
	c.Modes = &protocol.ModeSpecView{Min: 2, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Prevent all damage target instant or sorcery spell would deal this turn."},
		{Label: "Target player sacrifices an enchantment of their choice."},
		{Label: "Put a +1/+1 counter on target creature."},
		{Label: "Target creature you control fights target creature you don't control."},
	}}
	return c
}

func bulletCast(t *testing.T, id, label string, modes []int, picks ...map[string]any) legal.Move {
	t.Helper()
	m := castMove(t, 0, id, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes, "targets": picks})
	return m
}

func bulletPick(kind, id string, slot int) map[string]any {
	return map[string]any{"kind": kind, "id": id, "mode": slot}
}

// #7347, data35's cube 835104 A turn 7 (seat 0, ta11c-14-wug): my
// Undercover Crocodelf (6/6) against pin11's Twinblade Assassins (5/4).
func TestCounterBulletGoesOnTheBotsOwnCreature(t *testing.T) {
	croc := creature(cardID(1), 0, "Undercover Crocodelf", 6, 6)
	assassins := creature(cardID(2), 1, "Twinblade Assassins", 5, 4)
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(commandOfDromoka(id))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{croc, assassins,
			enchantment(cardID(3), 1, "Raiders' Spoils", "{3}{B}")}, manaLands(4, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"),
	)
	const onTheirs, onMine = "Edict and counter on the Assassins", "Edict and counter on the Crocodelf"
	const fightTheirs, fightMine = "Counter on the Assassins and fight", "Counter on the Crocodelf and fight"
	sacAt := bulletPick("player", seatID(1).String(), 0)
	edicts := []legal.Move{
		passMove(0),
		bulletCast(t, id, onTheirs, []int{1, 2}, sacAt, bulletPick("card", assassins.InstanceID, 1)),
		bulletCast(t, id, onMine, []int{1, 2}, sacAt, bulletPick("card", croc.InstanceID, 1)),
	}
	fights := []legal.Move{
		passMove(0),
		bulletCast(t, id, fightTheirs, []int{2, 3},
			bulletPick("card", assassins.InstanceID, 0), bulletPick("card", croc.InstanceID, 1), bulletPick("card", assassins.InstanceID, 1)),
		bulletCast(t, id, fightMine, []int{2, 3},
			bulletPick("card", croc.InstanceID, 0), bulletPick("card", croc.InstanceID, 1), bulletPick("card", assassins.InstanceID, 1)),
	}
	on := heuristic.New()
	cfg := heuristic.DefaultConfig()
	cfg.CounterBulletIsGift = false
	off := heuristic.NewWithConfig(cfg)
	for _, tc := range []struct {
		moves        []legal.Move
		theirs, mine string
	}{{edicts, onTheirs, onMine}, {fights, fightTheirs, fightMine}} {
		in := input(0, v, tc.moves...)
		if a, b := rankValue(t, on, in, tc.theirs), rankValue(t, off, in, tc.theirs); !(a < b) {
			t.Errorf("%q priced %.2f with the switch, %.2f without; want it lower", tc.theirs, a, b)
		}
		if got := chose(t, in, decide(t, on, in)); got != tc.mine {
			t.Errorf("chose %q; want %q", got, tc.mine)
		}
		if tc.theirs == onTheirs {
			if got := chose(t, in, decide(t, off, in)); got != tc.theirs {
				t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
			}
		}
	}
}
