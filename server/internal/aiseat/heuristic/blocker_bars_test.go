package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// blocker_bars_test.go pins Config.ReadBlockerBars (#7550) on the bot32
// audit's window, rebuilt by hand: seed 7600104, round 8, seat 0. Questing
// Beast and a Wurm face a seat on 6 whose creatures all have power 2 or
// less.
func barred(kind string, amount int) cardOpt {
	return func(c *protocol.CardView) {
		c.CantBeBlockedBy = append(c.CantBeBlockedBy, protocol.BlockerBarView{Kind: kind, Amount: &amount})
	}
}

func beastWindow(t *testing.T, blockerPower int) (protocol.GameView, []legal.Move) {
	t.Helper()
	beast, wurm := cardID(1), cardID(2)
	cards := []protocol.CardView{
		creature(beast, 0, "Questing Beast", 4, 4, barred("power_at_most", 2), func(c *protocol.CardView) {
			c.Abilities = []string{"vigilance", "deathtouch", "haste"}
		}),
		creature(wurm, 0, "Phyrexian Wurm", 3, 3),
		creature(cardID(901), 2, "Bear", 2, 2, tapped()),
		creature(cardID(902), 3, "Bear", 2, 2, tapped()),
	}
	for i := range 12 {
		cards = append(cards, creature(cardID(100+i), 1, "Human", blockerPower, 1, func(c *protocol.CardView) { c.IsToken = true }))
	}
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[1].Life = 6
	v := newView(seats, withBattlefield(cards...), withTurn(29, 0, "declare_attackers"))
	return v, []legal.Move{passMove(0), attackMove(t, 0, beast, 1), attackMove(t, 0, wurm, 1)}
}

func TestQuestingBeastIsNotPricedAsChumpedByAHuman(t *testing.T) {
	v, moves := beastWindow(t, 1)
	in := input(0, v, moves...)
	off := decideWith(t, in, func(c *heuristic.Config) { c.ReadBlockerBars = false })
	if !strings.Contains(off.Reason, " 0 through") {
		t.Fatalf("switch off: %q; want the audit's swing with 0 through, or this window shows nothing", off.Reason)
	}
	on := decideWith(t, in, nil)
	if got := chose(t, in, on); !strings.Contains(got, "Seat1") || strings.Contains(on.Reason, " 0 through") || !strings.Contains(on.Reason, "4 now") {
		t.Fatalf("decided %q (%s); want an attack that counts the Beast's 4 as connecting", got, on.Reason)
	}
}

// Humans with power 3 can block it, and nothing changes.
func TestABiggerCreatureStillBlocksQuestingBeast(t *testing.T) {
	v, moves := beastWindow(t, 3)
	in := input(0, v, moves...)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.ReadBlockerBars = false })
	if chose(t, in, on) != chose(t, in, off) || on.Reason != off.Reason {
		t.Errorf("on: %q (%s); off: %q (%s); want the same decision", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
}

// The blocker's side (#8392, Config.ReadAttackerBars), on the bot152
// audit's window rebuilt by hand: seed 1522000, turn 8, seat 2. Sidar
// Kondo's controller has 1/1 tokens; the seat it can kill has only ground
// creatures, each of which Sidar's rule keeps from blocking a creature with
// power 2 or less.
func cantBlockAttackers(kind string, amount int) cardOpt {
	return func(c *protocol.CardView) {
		c.CantBlockAttackers = append(c.CantBlockAttackers, protocol.AttackerBarView{Kind: kind, Amount: amount})
	}
}

func sidarWindow(t *testing.T, tokenPower int) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Sidar Kondo of Jamuraa", 2, 5, tapped()),
		creature(cardID(901), 2, "Bear", 2, 2, tapped()),
		creature(cardID(902), 3, "Bear", 2, 2, tapped()),
	}
	moves := []legal.Move{passMove(0)}
	for i := range 5 {
		id := cardID(10 + i)
		cards = append(cards, creature(id, 0, "Vampire", tokenPower, 1, func(c *protocol.CardView) { c.IsToken = true }))
		moves = append(moves, attackMove(t, 0, id, 1))
	}
	for i := range 4 {
		cards = append(cards, creature(cardID(100+i), 1, "Grizzly Bears", 2, 2, cantBlockAttackers("power_at_most", 2)))
	}
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	seats[1].Life = 5
	v := newView(seats, withBattlefield(cards...), withTurn(29, 0, "declare_attackers"))
	return v, moves
}

func TestTokensUnderSidarKondoAttackPastGroundBlockers(t *testing.T) {
	v, moves := sidarWindow(t, 1)
	in := input(0, v, moves...)
	off := decideWith(t, in, func(c *heuristic.Config) { c.ReadAttackerBars = false })
	if got := chose(t, in, off); strings.Contains(got, "Seat1") {
		t.Fatalf("switch off: %q (%s); want the audit's pass, the tokens priced as blocked, or this window shows nothing", got, off.Reason)
	}
	on := decideWith(t, in, nil)
	if got := chose(t, in, on); !strings.Contains(got, "Seat1") || !strings.Contains(on.Reason, "for the kill") {
		t.Fatalf("decided %q (%s); want the unblockable tokens sent for the kill at the seat on 5", got, on.Reason)
	}
}

// Tokens with power 3 can be blocked, and nothing changes.
func TestBiggerTokensUnderSidarKondoAreStillBlockable(t *testing.T) {
	v, moves := sidarWindow(t, 3)
	in := input(0, v, moves...)
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.ReadAttackerBars = false })
	if chose(t, in, on) != chose(t, in, off) || on.Reason != off.Reason {
		t.Errorf("on: %q (%s); off: %q (%s); want the same decision", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
}
