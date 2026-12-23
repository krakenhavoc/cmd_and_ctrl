package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_bullets_test.go is data35's Config.EmptyEdictBullets: a modal
// edict bullet at a player with nothing to sacrifice is worth nothing.

func dromokasCommand(id string) protocol.CardView {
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

// commandCast casts the Command naming modes, with its picks given as
// (kind, id, mode slot) in order.
func commandCast(t *testing.T, id, label string, modes []int, picks ...map[string]any) legal.Move {
	t.Helper()
	m := castMove(t, 0, id, label)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes, "targets": picks})
	return m
}

func pick(kind, id string, slot int) map[string]any {
	return map[string]any{"kind": kind, "id": id, "mode": slot}
}

// data35, cube 835104 A turn 7 (seat 0, ta11c-14-wug): Undercover
// Crocodelf against Twinblade Assassins, and the Assassins' controller
// has no enchantment.
func TestCommandPrefersTheCounterOverAnEdictThatTakesNothing(t *testing.T) {
	for _, tc := range []struct {
		name        string
		enchantment bool
	}{{"no enchantment", false}, {"an enchantment", true}} {
		t.Run(tc.name, func(t *testing.T) {
			croc := creature(cardID(1), 0, "Undercover Crocodelf", 6, 6)
			assassins := creature(cardID(2), 1, "Twinblade Assassins", 5, 4)
			board := []protocol.CardView{croc, assassins}
			if tc.enchantment {
				board = append(board, enchantment(cardID(3), 1, "Raiders' Spoils", "{3}{B}"))
			}
			id := cardID(20)
			v := newView(
				[]protocol.PlayerView{newSeat(0, withHand(dromokasCommand(id))), newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(append(board, manaLands(4, 0, 100)...)...),
				withTurn(7, 0, "precombat_main"),
			)
			const sac, counter = "Edict and fight", "Counter and fight"
			in := input(0, v, passMove(0),
				commandCast(t, id, sac, []int{1, 3},
					pick("player", seatID(1).String(), 0), pick("card", croc.InstanceID, 1), pick("card", assassins.InstanceID, 1)),
				commandCast(t, id, counter, []int{2, 3},
					pick("card", croc.InstanceID, 0), pick("card", croc.InstanceID, 1), pick("card", assassins.InstanceID, 1)))
			on := heuristic.New()
			cfg := heuristic.DefaultConfig()
			cfg.EmptyEdictBullets = false
			off := heuristic.NewWithConfig(cfg)
			sacOn, sacOff := rankValue(t, on, in, sac), rankValue(t, off, in, sac)
			if tc.enchantment {
				if sacOn != sacOff {
					t.Errorf("the edict at a player with an enchantment priced %.3f with the switch, %.3f without; want it kept", sacOn, sacOff)
				}
				return
			}
			if !(sacOn < sacOff) {
				t.Errorf("the edict at a player with no enchantment priced %.3f with the switch, %.3f without; want it lower", sacOn, sacOff)
			}
			if got := chose(t, in, decide(t, on, in)); got != counter {
				t.Errorf("the heuristic chose %q, want the counter on the Crocodelf with the fight", got)
			}
			if got := chose(t, in, decide(t, off, in)); got != sac {
				t.Errorf("with EmptyEdictBullets off the heuristic chose %q; the test no longer shows the difference", got)
			}
		})
	}
}
