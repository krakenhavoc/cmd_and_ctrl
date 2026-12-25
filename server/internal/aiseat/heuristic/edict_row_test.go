package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_row_test.go is Config.PriceEdictRows (edict_row.go): Professor
// Onyx's −3, "Each opponent sacrifices a creature with the greatest
// power among creatures that player controls", was priced −0.70 beside
// a +1 at 0.90 and never used in 102 precon games.

const (
	onyxPlus  = "Professor Onyx: +1: You lose 1 life. Look at the top three cards of your library. Put one of them into your hand and the rest into your graveyard."
	onyxMinus = "Professor Onyx: −3: Each opponent sacrifices a creature with the greatest power among creatures that player controls."
)

// onyxTable is seat 0 in its own first main phase with Professor Onyx
// (loyalty 5) and each opponent holding the given creatures.
func onyxTable(t *testing.T, opposing ...protocol.CardView) aiseat.Input {
	t.Helper()
	onyx := protocol.CardView{
		InstanceID: cardID(1), Name: "Professor Onyx",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Liliana", ManaCost: "{4}{B}{B}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 5},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: onyxPlus[len("Professor Onyx: "):]},
			{Index: 1, Ref: "own:1", Label: onyxMinus[len("Professor Onyx: "):]},
		},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{onyx}, opposing...)...), withTurn(9, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	row := func(i int, label string, loyalty int) legal.Move {
		return legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: label, Source: uuid.MustParse(onyx.InstanceID),
			Params: mustJSON(t, map[string]any{"source_card_id": onyx.InstanceID, "ability_index": i}),
			Cost:   &legal.MoveCost{Loyalty: loyalty},
		}
	}
	return input(0, v, passMove(0), row(0, onyxPlus, 1), row(1, onyxMinus, -3))
}

// Three opponents each with a big creature: the edict takes three, and
// the bot uses the −3.
func TestOnyxEdictsThreeBigCreatures(t *testing.T) {
	in := onyxTable(t,
		creature(cardID(11), 1, "Craterhoof Behemoth", 5, 5),
		creature(cardID(12), 2, "Ghalta, Primal Hunger", 12, 12),
		creature(cardID(13), 3, "Hydra Broodmaster", 7, 7),
	)
	off := heuristic.DefaultConfig()
	off.PriceEdictRows = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == onyxMinus {
		t.Fatalf("without the switch the heuristic chose the −3: the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onyxMinus {
		t.Errorf("the heuristic chose %q, want the −3 at three opposing bodies", got)
	}
}

// No opposing creature: the edict takes nothing and the +1 is the play.
func TestOnyxEdictIdleWithNoCreatures(t *testing.T) {
	in := onyxTable(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == onyxMinus {
		t.Errorf("the heuristic chose the −3 with no opposing creature")
	}
}

// #8187: seed 11300300 round 14 in small. One opponent holds a 16/16
// beside 1/1s: the edict takes the 16/16, not a 1/1, so the −3 is used.
func TestOnyxEdictTakesTheGreatestPower8187(t *testing.T) {
	in := onyxTable(t,
		creature(cardID(11), 1, "Bird", 16, 16),
		creature(cardID(12), 1, "Rabbit", 1, 1),
		creature(cardID(13), 1, "Rabbit", 1, 1),
		creature(cardID(14), 1, "Tataru Taru", 0, 3),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != onyxMinus {
		t.Errorf("the heuristic chose %q, want the −3 at the 16/16", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceGreatestPowerEdict = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == onyxMinus {
		t.Errorf("without PriceGreatestPowerEdict the heuristic chose the −3: the test shows nothing")
	}
}

// A small greatest power is still a small edict: a 3/3 token is not
// worth three of Onyx's loyalty.
func TestOnyxEdictSmallGreatestPowerStaysIdle8187(t *testing.T) {
	in := onyxTable(t,
		creature(cardID(11), 1, "Beast", 3, 3, func(c *protocol.CardView) { c.IsToken = true }),
		creature(cardID(12), 1, "Rabbit", 1, 1),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == onyxMinus {
		t.Errorf("the heuristic chose the −3 at a 3/3 token")
	}
}
