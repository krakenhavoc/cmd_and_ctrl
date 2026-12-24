package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// finisher_test.go — #6594: a team pump on a cast (Overrun, Craterhoof
// Behemoth's enters effect) is worth the attack it makes and the kill, so
// the bot casts it over ramp when it turns a short swing lethal.

func overrunCard(id string) protocol.CardView {
	c := spell(id, 0, "Overrun", "{2}{G}{G}{G}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"trample"}}}
	return c
}

func craterhoofCard(id string) protocol.CardView {
	c := creature(id, 0, "Craterhoof Behemoth", 5, 5, keywords("haste"))
	c.TypeLine = "Creature — Beast"
	c.ManaCost = "{5}{G}{G}{G}"
	c.Purpose = &protocol.PurposeView{
		TeamPump:            &protocol.PumpView{Power: 1, Toughness: 1, Keywords: []string{"trample"}},
		TeamPumpPerCreature: true,
	}
	return c
}

func kodamasReach(id string) protocol.CardView {
	c := spell(id, 0, "Kodama's Reach", "{2}{G}")
	c.TypeLine = "Sorcery — Arcane"
	c.Purpose = &protocol.PurposeView{Lands: 1, Tutors: 1}
	return c
}

func finisherForests(n, from int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, manaLand(cardID(from+i), 0, "Forest", "Basic Land — Forest", "{G}"))
	}
	return out
}

func finisherBears(n, from, controller int, opts ...cardOpt) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, creature(cardID(from+i), controller, "Bear", 2, 2, opts...))
	}
	return out
}

func noFinishers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceFinishers = false
	// #6610's kill search finds the same kills; off, as it was then.
	cfg.SearchLethal = false
	return heuristic.NewWithConfig(cfg)
}

// The issue's first window: Craterhoof with five ready creatures, an
// opponent at 11 with two untapped blockers. Without the Hoof two 2/2s
// get through at most; with it every creature is a 8/8 trampler and the
// Hoof an 11/11. The bot cast Kodama's Reach.
func TestCraterhoofIsCastForTheKillOverRamp(t *testing.T) {
	hoof, reach := craterhoofCard(cardID(1)), kodamasReach(cardID(2))
	board := append(finisherForests(8, 40), finisherBears(5, 10, 0)...)
	board = append(board, finisherBears(2, 20, 1)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hoof, reach)), newSeat(1, withLife(11))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Kodama's Reach"), castMove(t, 0, cardID(1), "Cast Craterhoof Behemoth")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 {
		t.Fatalf("cast %q (%s), want Craterhoof for the kill", moves[i].Label, why)
	}
	if !strings.Contains(why, "lethal") {
		t.Errorf("reason %q does not name the kill", why)
	}
	in := input(0, v, moves...)
	on := rankValue(t, heuristic.New(), in, moves[2].Label)
	off := rankValue(t, noFinishers(), in, moves[2].Label)
	if on-off < heuristic.DefaultConfig().LethalBonus {
		t.Errorf("the Hoof is priced %g with the finisher price and %g without: the kill should add at least LethalBonus", on, off)
	}
}

// The third window: Overrun with two ready creatures, an opponent at 6
// with one blocker. Without it one 2/2 gets through; with it a 5/5
// trampler is blocked by a 2/2 and the other connects, 5 + 3 = 8.
func TestOverrunIsCastForTheKill(t *testing.T) {
	over := overrunCard(cardID(1))
	gnaw := creature(cardID(2), 0, "Old Gnawbone", 7, 7, keywords("flying"))
	gnaw.ManaCost = "{5}{G}{G}"
	board := append(finisherForests(7, 40), finisherBears(2, 10, 0)...)
	board = append(board, finisherBears(1, 20, 1)...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(over, gnaw)), newSeat(1, withLife(6))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Old Gnawbone"), castMove(t, 0, cardID(1), "Cast Overrun")}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Fatalf("cast %q (%s), want Overrun for the kill", moves[i].Label, why)
	}
	if i, _ := decideOn(t, noFinishers(), v, moves...); i == 2 {
		t.Errorf("PriceFinishers off cast Overrun; the back-out should keep the old price, which took Old Gnawbone")
	}
}

// With no creature that can swing this turn, or after combat, Overrun
// makes nothing and is priced as it was. #7697 (FinishersCountPayment)
// then takes the proxy away before combat, so the bot passes: compared
// here with that switch off, and checked on its own below.
func TestOverrunWithNothingToSwingIsNotAFinisher(t *testing.T) {
	over := overrunCard(cardID(1))
	for name, tc := range map[string]struct {
		board []protocol.CardView
		step  string
	}{
		"summoning-sick team": {append(finisherForests(5, 40), finisherBears(3, 10, 0, sick())...), "precombat_main"},
		"after combat":        {append(finisherForests(5, 40), finisherBears(3, 10, 0)...), "postcombat_main"},
	} {
		t.Run(name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0, withHand(over)), newSeat(1, withLife(6))},
				withBattlefield(tc.board...), withTurn(9, 0, tc.step))
			moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Overrun")}
			on := rankValue(t, finishersFree(), input(0, v, moves...), moves[1].Label)
			off := rankValue(t, noFinishers(), input(0, v, moves...), moves[1].Label)
			if on != off {
				t.Errorf("Overrun priced %g with the finisher price, %g without; want the same", on, off)
			}
			if tc.step == "precombat_main" {
				if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
					t.Errorf("#7697: cast an Overrun nothing can swing with: %s", why)
				}
			}
		})
	}
}

func exsanguinateCast(t *testing.T, id string, x int) legal.Move {
	m := castMove(t, 0, id, fmt.Sprintf("Cast Exsanguinate (X=%d)", x))
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x})
	return m
}

// Exsanguinate at an X that kills an opponent is cast over ramp; one
// that kills nobody keeps a small price for the life it drains.
func TestExsanguinateIsCastForTheKill(t *testing.T) {
	ex := spell(cardID(1), 0, "Exsanguinate", "{X}{B}{B}")
	ex.TypeLine = "Sorcery"
	ex.Purpose = &protocol.PurposeView{LoseLifeEachOpponentX: true}
	reach := kodamasReach(cardID(2))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(ex, reach)), newSeat(1, withLife(4)), newSeat(2, withLife(20)), newSeat(3, withLife(25))},
		withBattlefield(finisherForests(6, 40)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(2), "Cast Kodama's Reach"), exsanguinateCast(t, cardID(1), 3), exsanguinateCast(t, cardID(1), 4)}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 3 {
		t.Fatalf("chose %q (%s), want Exsanguinate at X=4 for the kill", moves[i].Label, why)
	}
	in := input(0, v, moves...)
	on3 := rankValue(t, heuristic.New(), in, moves[2].Label)
	on4 := rankValue(t, heuristic.New(), in, moves[3].Label)
	if on4-on3 < heuristic.DefaultConfig().LethalBonus {
		t.Errorf("X=4 is priced %g and X=3 %g: the kill should add LethalBonus", on4, on3)
	}
}
