package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// locked_turn_test.go is Config.ActBeforeLockedTurn (#6696,
// judged-ef05687d-1492-s1): instant removal held for a turn the bot can't
// cast in, while that turn's swing kills it.

func holdsThroughLock() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ActBeforeLockedTurn = false
	return heuristic.NewWithConfig(c)
}

// lockTable is a three-seat table: the bot, at `life`, holds a Mortify-like
// instant. Seat 2 has a 9/9 flyer and a 6/6 flyer, and the 6/6 stops the
// bot casting in seat 2's turn when lock is set.
func lockTable(t *testing.T, life int, lock bool, active int, step string, opts ...func(*protocol.GameView)) aiseat.Input {
	t.Helper()
	flying := func(c *protocol.CardView) { c.Abilities = []string{"flying"} }
	big := creature(cardID(1), 2, "Big Flyer", 9, 9, flying)
	locker := creature(cardID(2), 2, "Locker", 6, 6, flying)
	if lock {
		locker.AbilityRows = []protocol.AbilityRowView{{Kind: "static",
			Label: "Your opponents can't cast spells during your turn.", LocksOpponentsOnYourTurn: true}}
	}
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(myMortify(mine))), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{big, locker}, manaLands(3, 0, 100)...)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	for _, o := range opts {
		o(&v)
	}
	return input(0, v, passMove(0), castMove(t, 0, mine, "Mortify the Big Flyer", cardTarget(big.InstanceID)))
}

func TestRemovalIsNotHeldForATurnTheBotCannotCastIn(t *testing.T) {
	for _, w := range []struct {
		active int
		step   string
	}{
		{0, "precombat_main"},
		{0, "postcombat_main"},
		// The turn before the locked one.
		{1, "end"},
	} {
		in := lockTable(t, 14, true, w.active, w.step)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Mortify the Big Flyer" {
			t.Errorf("seat %d's %s: chose %q, want the removal: 15 flying power kills the bot in a turn it can't cast in", w.active, w.step, got)
		}
		if got := chose(t, in, decide(t, holdsThroughLock(), in)); got == "Mortify the Big Flyer" {
			t.Errorf("seat %d's %s: with ActBeforeLockedTurn off it cast the removal; the switch is not what fixes it", w.active, w.step)
		}
	}
}

// The removal is still held when the bot can cast in that turn, when the
// swing does not kill it, when the swing kills it with or without the
// pick, and when the bot's blockers stop it.
func TestRemovalIsStillHeldOtherwise(t *testing.T) {
	reach := func(id string) protocol.CardView {
		return creature(id, 0, "Spider", 0, 4, func(c *protocol.CardView) { c.Abilities = []string{"reach"} })
	}
	for _, tc := range []struct {
		name string
		in   aiseat.Input
	}{
		{"no lock", lockTable(t, 14, false, 0, "precombat_main")},
		{"not lethal", lockTable(t, 30, true, 0, "precombat_main")},
		{"lethal without the pick too", lockTable(t, 6, true, 0, "precombat_main")},
		{"blocked", lockTable(t, 14, true, 0, "precombat_main", func(v *protocol.GameView) {
			v.Battlefield.Cards = append(v.Battlefield.Cards, reach(cardID(50)), reach(cardID(51)))
		})},
	} {
		if got := chose(t, tc.in, decide(t, heuristic.New(), tc.in)); got == "Mortify the Big Flyer" {
			t.Errorf("%s: cast the removal, want it held for an opponent's turn", tc.name)
		}
	}
}

func TestActBeforeLockedTurnIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().ActBeforeLockedTurn {
		t.Error("DefaultConfig has ActBeforeLockedTurn off")
	}
	if heuristic.BaselineConfig().ActBeforeLockedTurn {
		t.Error("BaselineConfig has ActBeforeLockedTurn on")
	}
}
