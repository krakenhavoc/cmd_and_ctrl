package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_crack_test.go pins Config.CrackBackReadsGoad (goad_crack.go).

func goadedBy(seats ...int) cardOpt {
	return func(c *protocol.CardView) {
		for _, s := range seats {
			c.Goaders = append(c.Goaders, seatID(s).String())
			c.GoadedBy = seatID(s).String()
		}
	}
}

func mustAttack() cardOpt { return func(c *protocol.CardView) { c.MustAttack = true } }

// At 4 life against seat 2's 4/4, the Bear is the only blocker. The 4/4
// is goaded by the bot, and seat 1 is there for it to attack, so it
// cannot swing at the bot before the bot's next turn: the Bear's attack
// at the open seat 1 costs no defence (seed 154504 round 7, cut down:
// the bot passed with Morska and Overseer of the Damned goaded).
func TestGoadedOpponentIsNoCrackBack(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear", 2, 2),
		creature(cardID(900), 2, "Goaded Ogre", 4, 4, tapped(), goadedBy(0)),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); the 4/4 the bot goaded cannot swing at it, so the Bear attacks", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackBackReadsGoad = false })
	if got := chose(t, in, off); !strings.Contains(got, "Pass") {
		t.Fatalf("switch off: decided %q (%s); want the old pass", got, off.Reason)
	}
}

// The same 4/4, goaded by seat 1 and not by the bot, still swings at it:
// the Bear stays home.
func TestGoadByAnotherSeatStillCracksBack(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear", 2, 2),
		creature(cardID(900), 2, "Goaded Ogre", 4, 4, tapped(), goadedBy(1)),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); a goad by another seat leaves the 4/4 free to swing at the bot", got, d.Reason)
	}
}

// With the bot's goad on it but no other live seat to attack, the 4/4
// may attack the bot (CR 701.15b: "if able"): the Bear stays home.
func TestGoadedOpponentWithNoOtherSeatCracksBack(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear", 2, 2),
		creature(cardID(900), 2, "Goaded Ogre", 4, 4, tapped(), goadedBy(0)),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1, withEliminated()), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 2))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); with no one else to attack the goaded 4/4 swings at the bot", got, d.Reason)
	}
}

// The bot's goaded 1/1 owes an attack this combat, so it is not home on
// the opponents' turns: the 3/3 Bear is the only blocker left against
// seat 2's 4/4 at 4 life, and the owed attack goes first while the Bear
// stays. Off, the 1/1 "chumps" the 4/4 from home and the Bear swings.
func TestOwedAttackerIsNoBlockerAtHome(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Bear", 3, 3),
		creature(cardID(2), 0, "Goaded Goblin", 1, 1, goadedBy(2), mustAttack()),
		creature(cardID(900), 2, "Ogre", 4, 4, tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(21, 0, "declare_attackers"))
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(2), 1)}
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if d.Index != 1 {
		t.Fatalf("decided %q (%s); the owed 1/1 attacks and the Bear stays home", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackBackReadsGoad = false })
	if off.Index != 0 {
		t.Fatalf("switch off: decided %q (%s); want the old Bear attack", chose(t, in, off), off.Reason)
	}
}
