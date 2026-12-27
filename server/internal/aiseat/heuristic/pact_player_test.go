package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pact_player_test.go covers Config.PactPicksWeakestSeat (#9072): Tenuous
// Truce, an Aura that draws a card a round for the player it enchants as
// well as for the bot, goes where that card helps least.

func noPact(c *heuristic.Config) { c.PactPicksWeakestSeat = false }

const pactAt = "Cast Tenuous Truce targeting heuristic"

// pactBoard is seat 0 in its precombat main phase with an Aura of the given
// purpose in hand, a cast at each opponent on offer, over board.
func pactBoard(t *testing.T, purpose *protocol.PurposeView, lives []int, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	c := spell(cardID(1), 0, "Tenuous Truce", "{1}{W}")
	c.TypeLine = "Enchantment — Aura"
	c.Purpose = purpose
	seats := []protocol.PlayerView{newSeat(0, withHand(c))}
	moves := []string{}
	for i, l := range lives {
		seats = append(seats, newSeat(i+1, withLife(l)))
		moves = append(moves, pactAt+string(rune('1'+i)))
	}
	v := newView(seats, withBattlefield(append(swamps(4, 40), board...)...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0))
	for i, m := range moves {
		in.Moves = append(in.Moves, castMove(t, 0, cardID(1), m, playerTarget(i+1)))
	}
	return in
}

func truce() *protocol.PurposeView {
	return &protocol.PurposeView{Aura: "harm", EnchantedPlayerDraws: 1}
}

func pactPick(t *testing.T, p *heuristic.Policy, in aiseat.Input) string {
	t.Helper()
	return in.Moves[decide(t, p, in).Index].Label
}

func leadersBoard() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(10), 1, "Wurm", 7, 7), creature(cardID(11), 1, "Dragon", 6, 6),
		creature(cardID(12), 2, "Ogre", 4, 4), creature(cardID(13), 3, "Bear", 2, 2),
	}
}

func TestPactPicksWeakestSeatSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().PactPicksWeakestSeat || heuristic.BaselineConfig().PactPicksWeakestSeat {
		t.Error("want PactPicksWeakestSeat on in DefaultConfig and off in BaselineConfig")
	}
}

// The issue's board: a leader on 57 and two seats around 30. The pact goes
// on the seat with the least board, and it is still worth casting.
func TestAPactStaysOffTheLeader(t *testing.T) {
	in := pactBoard(t, truce(), []int{57, 31, 30}, leadersBoard()...)
	if got := pactPick(t, heuristic.New(), in); got != pactAt+"3" {
		t.Errorf("chose %q, want the weakest seat", got)
	}
	if got := pactPick(t, withConfig(noPact), in); got != pactAt+"1" {
		t.Errorf("switch off chose %q, want the leader as before (the test no longer shows the difference)", got)
	}
	p := heuristic.New()
	one, two, three := rankValue(t, p, in, pactAt+"1"), rankValue(t, p, in, pactAt+"2"), rankValue(t, p, in, pactAt+"3")
	if !(one < two && two < three) {
		t.Errorf("priced %.2f, %.2f, %.2f; want less the bigger the threat", one, two, three)
	}
}

// Both draw only while the enchanted player lasts, so of two seats alike but
// for life the one on 3 is passed over.
func TestAPactGoesOnASeatThatLasts(t *testing.T) {
	in := pactBoard(t, truce(), []int{57, 3, 30}, leadersBoard()[:2]...)
	if got := pactPick(t, heuristic.New(), in); got != pactAt+"3" {
		t.Errorf("chose %q, want the seat on 30", got)
	}
}

// Heads-up the one opponent has all of the card, so the pact is worth less
// than at a table that shares it.
func TestAPactIsWorthLessHeadsUp(t *testing.T) {
	table := pactBoard(t, truce(), []int{30, 30, 30})
	duel := pactBoard(t, truce(), []int{30})
	if a, b := rankValue(t, heuristic.New(), duel, pactAt+"1"), rankValue(t, heuristic.New(), table, pactAt+"1"); a >= b {
		t.Errorf("heads-up %.2f, at a table %.2f; want less heads-up", a, b)
	}
}

// A Curse gives its player nothing: declared or not, its price is the same
// with the switch on and off.
func TestTruePlayerCursesKeepTheirPrice(t *testing.T) {
	for name, purpose := range map[string]*protocol.PurposeView{"undeclared": nil, "harm": {Aura: "harm"}} {
		in := pactBoard(t, purpose, []int{57, 3, 30}, leadersBoard()...)
		for _, seat := range []string{"1", "2", "3"} {
			on, off := rankValue(t, heuristic.New(), in, pactAt+seat), rankValue(t, withConfig(noPact), in, pactAt+seat)
			if math.Abs(on-off) > 1e-9 {
				t.Errorf("%s at seat %s: %.2f with the switch, %.2f without", name, seat, on, off)
			}
		}
	}
}
