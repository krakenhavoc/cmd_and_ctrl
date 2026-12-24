package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_sturdy_test.go is #6724's Config.RaceSturdySeat and
// Config.RaceBeforeUltimate (race_sturdy.go).

// sturdyTable is judged-6574b032-1382-s1 cut down: one 10/10 flier that
// can attack and three more fliers that can next turn. Seat 1 is open at life;
// seat 2 is on 12 with an untapped 4/4 flying commander.
func sturdyTable(t *testing.T, life int) aiseat.Input {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "The Ur-Dragon", 10, 10, keywords("flying")),
		creature(cardID(2), 0, "Tiamat", 7, 7, keywords("flying"), sick()),
		creature(cardID(3), 0, "Teval", 7, 7, keywords("flying"), sick()),
		creature(cardID(4), 0, "Ziatora", 8, 8, keywords("flying"), sick()),
		creature(cardID(20), 2, "Aurelia", 4, 4, keywords("flying"), commander()),
	}
	// Seat 2 can cast its commander again, so her chump block is free.
	cards = append(cards, manaLands(3, 2, 40)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(life)), newSeat(2, withLife(12))},
		withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2))
}

func TestRacePrefersTheSeatWithDamageToSpare(t *testing.T) {
	// 10 now + 32 next turn at 40: one blocker or one removal ends it.
	in := sturdyTable(t, 40)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Errorf("decided %q (%s), want the race at the seat on 12", got, d.Reason)
	}
	// Config.RaceSpendsSpareReserve (#7413) sends this cut-down table's
	// race at seat 2 as well, so it is off on both sides here. The full
	// board of judged-6574b032-1382-s1 needs RaceSturdySeat with it on.
	alone := func(c *heuristic.Config) { c.RaceSpendsSpareReserve = false }
	d = decideWith(t, in, alone)
	if got := chose(t, in, d); !strings.Contains(got, "Seat2") {
		t.Errorf("RaceSturdySeat alone: decided %q (%s), want the race at the seat on 12", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { alone(c); c.RaceSturdySeat = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat1") {
		t.Errorf("switch off: decided %q (%s); the test no longer shows the judged window", got, off.Reason)
	}
	// At 30 both races survive losing the Dragon, and the open seat takes
	// the damage for certain.
	in = sturdyTable(t, 30)
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") {
		t.Errorf("decided %q (%s), want the open seat when both races are sturdy", got, d.Reason)
	}
}

// ultimateTable is judged-70a39372-2341-s3 cut down: the last opponent
// has no creature and Tezzeret on loyalty (ultimate at 6). The bot's 2/1,
// 3/3 and 1/1 can attack, and a sick 5/4 next turn. third keeps another
// opponent in the game.
func ultimateTable(t *testing.T, life, loyalty int, third bool) aiseat.Input {
	t.Helper()
	tezz := walkerCard(cardID(30), 1, "Tezzeret, Betrayer of Flesh", loyalty)
	tezz.StartingLoyalty = 4
	for i, n := range []int{1, -2, -6} {
		tezz.ActivatedAbilities = append(tezz.ActivatedAbilities, protocol.ActivatedAbilityView{Index: i, LoyaltyCost: &n})
	}
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bloodghast", 2, 1), creature(cardID(2), 0, "Warren Soultrader", 3, 3),
		creature(cardID(3), 0, "Typhoid Rats", 1, 1), creature(cardID(4), 0, "Syr Konrad", 5, 4, sick()), tezz,
	}
	seats := []protocol.PlayerView{newSeat(0, withLife(6)), newSeat(1, withLife(life))}
	if third {
		seats = append(seats, newSeat(2, withLife(30)))
	}
	v := newView(seats, withBattlefield(cards...), withTurn(44, 0, "declare_attackers"))
	moves := []legal.Move{passMove(0)}
	for i := 1; i <= 3; i++ {
		moves = append(moves, attackMove(t, 0, cardID(i), 1), walkerAttackMove(t, 0, cardID(i), cardID(30), "Tezzeret"))
	}
	return input(0, v, moves...)
}

func TestTheLastOpponentDiesBeforeTheUltimate(t *testing.T) {
	atSeat := func(in aiseat.Input, d aiseat.Decision) bool { return strings.Contains(chose(t, in, d), "Seat1") }
	in := ultimateTable(t, 11, 5, false)
	if d := decide(t, heuristic.New(), in); !atSeat(in, d) {
		t.Errorf("decided %q (%s), want the attack at the last opponent", chose(t, in, d), d.Reason)
	}
	if d := decideWith(t, in, func(c *heuristic.Config) { c.RaceBeforeUltimate = false }); atSeat(in, d) {
		t.Errorf("switch off: decided %q (%s); the test no longer shows the judged window", chose(t, in, d), d.Reason)
	}
	for _, tc := range []struct {
		name          string
		life, loyalty int
		third         bool
	}{
		{"the ultimate can be used next turn", 11, 6, false},
		{"another opponent is left", 11, 5, true},
		{"the race has nothing to spare", 16, 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := ultimateTable(t, tc.life, tc.loyalty, tc.third)
			if d := decide(t, heuristic.New(), in); atSeat(in, d) {
				t.Errorf("decided %q (%s), want the planeswalker first", chose(t, in, d), d.Reason)
			}
		})
	}
}
