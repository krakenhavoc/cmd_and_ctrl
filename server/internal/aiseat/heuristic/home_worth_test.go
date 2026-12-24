package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// home_worth_test.go pins #7640's three switches (home_worth.go): a
// creature kept home that protects nothing.

func ownedBy(seat int) cardOpt {
	return func(c *protocol.CardView) { c.Owner = seatID(seat).String() }
}

// stolen is the log of seat 0 taking card id from seat 1 this turn, by an
// ability with this label, or by a spell with it empty.
func stolen(turn int, id, source, label string) viewOpt {
	from := 1
	return withLog(
		protocol.LogEvent{Seq: 1, Kind: protocol.LogResolve, Turn: turn, Batch: 7, Seat: 0, CardID: source, Label: label},
		protocol.LogEvent{Seq: 2, Kind: protocol.LogControl, Turn: turn, Batch: 7, Seat: 0, TargetSeat: &from, CardID: id},
	)
}

const (
	untilEOT = "Coercive Recruiter — gain control of target creature until end of turn"
	forGood  = "Agent of Treachery — gain control of target permanent"
)

// homeChoice decides in with the config changed by mut and names the move.
func homeChoice(t *testing.T, seats []protocol.PlayerView, cards []protocol.CardView, moves []legal.Move, mut func(*heuristic.Config), opts ...viewOpt) (string, string) {
	t.Helper()
	opts = append([]viewOpt{withBattlefield(cards...), withTurn(21, 0, "declare_attackers")}, opts...)
	in := input(0, newView(seats, opts...), append([]legal.Move{passMove(0)}, moves...)...)
	d := decideWith(t, in, mut)
	return chose(t, in, d), d.Reason
}

// borrowedBoard is the bot at 4 life with a 3/3 it stole from seat 1,
// which has a 4/4 to swing back with.
func borrowedBoard() ([]protocol.PlayerView, []protocol.CardView) {
	return []protocol.PlayerView{newSeat(0, withLife(4)), newSeat(1), newSeat(2)}, []protocol.CardView{
		creature(cardID(1), 0, "Stolen Ogre", 3, 3, ownedBy(1), keywords("haste")),
		creature(cardID(900), 1, "Hill Giant", 4, 4),
		creature(cardID(901), 2, "Wall of Air", 1, 5),
	}
}

// The Ogre is seat 1's again before seat 1 attacks, so it holds nothing
// back and attacks, into a creature that would kill it.
func TestBorrowedCreatureAttacks(t *testing.T) {
	seats, cards := borrowedBoard()
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2)}
	log := stolen(21, cardID(1), cardID(50), untilEOT)
	if got, why := homeChoice(t, seats, cards, moves, nil, log); !strings.Contains(got, "Attack") {
		t.Errorf("decided %q (%s); the Ogre is the bot's this turn only, so it attacks", got, why)
	}
	off := func(c *heuristic.Config) { c.BorrowedCreaturesAttack = false }
	if got, why := homeChoice(t, seats, cards, moves, off, log); !strings.Contains(got, "Pass") {
		t.Errorf("switch off: decided %q (%s); want the old pass", got, why)
	}
}

// A spell that declares the clause (Act of Treason) is read off its card.
func TestBorrowedBySpellAttacks(t *testing.T) {
	seats, cards := borrowedBoard()
	treason := protocol.CardView{InstanceID: cardID(50), Name: "Act of Treason", TypeLine: "Sorcery",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Threatens: true}}}}
	seats[0].Graveyard.Cards = append(seats[0].Graveyard.Cards, treason)
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1)}
	if got, why := homeChoice(t, seats, cards, moves, nil, stolen(21, cardID(1), cardID(50), "")); !strings.Contains(got, "Attack") {
		t.Errorf("decided %q (%s); Act of Treason's creature goes back at end of turn", got, why)
	}
}

// A creature the bot keeps still blocks: stolen for good, taken on an
// earlier turn, or its own.
func TestKeptCreatureStaysHome(t *testing.T) {
	seats, cards := borrowedBoard()
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2)}
	for name, log := range map[string]viewOpt{
		"for good":        stolen(21, cardID(1), cardID(50), forGood),
		"an earlier turn": stolen(17, cardID(1), cardID(50), untilEOT),
		"no log":          withLog(),
	} {
		if got, why := homeChoice(t, seats, cards, moves, nil, log); !strings.Contains(got, "Pass") {
			t.Errorf("%s: decided %q (%s); the Ogre is the blocker that holds the 4/4", name, got, why)
		}
	}
}

// doomedMoves are the bot's Drake and Bear at seat 1, the only one left.
func doomedMoves(t *testing.T) []legal.Move {
	return []legal.Move{attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(2), 1)}
}

func doomedBoard(giant int) []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(1), 0, "Drake", 3, 3, keywords("flying")),
		creature(cardID(2), 0, "Bear", 2, 2),
		creature(cardID(900), 1, "Hydra", giant, giant, keywords("trample", "vigilance")),
		creature(cardID(901), 1, "Squire", 1, 1),
	}
}

// At 20 life against one opponent's 40/40 trampler, a Drake at home absorbs
// 3 of 40: it saves nothing, so it takes its free 3 damage in the air.
func TestDoomedKeepsNothingHome(t *testing.T) {
	seats := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(10)), newSeat(2, withEliminated())}
	if got, why := homeChoice(t, seats, doomedBoard(40), doomedMoves(t), nil); !strings.Contains(got, "Attack") {
		t.Errorf("decided %q (%s); nothing at home stops 40 trample damage, so the Drake attacks", got, why)
	}
	off := func(c *heuristic.Config) { c.DoomedKeepsNothing = false }
	if got, why := homeChoice(t, seats, doomedBoard(40), doomedMoves(t), off); !strings.Contains(got, "Pass") {
		t.Errorf("switch off: decided %q (%s); want the old pass", got, why)
	}
}

// The same swing is held in every case where a creature at home may be what
// keeps the bot alive.
func TestNotDoomedKeepsBlockers(t *testing.T) {
	one := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(10)), newSeat(2, withEliminated())}
	// 24 trample less the 5 the two absorb is 19 without the Squire, which
	// may stay home: they live at 20.
	if got, why := homeChoice(t, one, doomedBoard(24), doomedMoves(t), nil); !strings.Contains(got, "Pass") {
		t.Errorf("24/24: decided %q (%s); the two blockers keep the bot at 1 life", got, why)
	}
	// A 6/6 in hand the open mana casts absorbs the rest of a 30/30.
	wurm := creature(cardID(60), 0, "Wurm", 6, 6)
	wurm.ManaCost = "{1}"
	hand := []protocol.PlayerView{newSeat(0, withLife(20), withHand(wurm)), newSeat(1, withLife(10)), newSeat(2, withEliminated())}
	board := append(doomedBoard(30), land(cardID(70), 0))
	if got, why := homeChoice(t, hand, board, doomedMoves(t), nil); !strings.Contains(got, "Pass") {
		t.Errorf("30/30 with a Wurm to cast: decided %q (%s); with the Wurm the blockers hold it to 19", got, why)
	}
	if got, why := homeChoice(t, one, doomedBoard(30), doomedMoves(t), nil); !strings.Contains(got, "Attack") {
		t.Errorf("30/30 without the Wurm: decided %q (%s); 25 gets through at 20 life", got, why)
	}
	// 5 power is no two-turn kill at 11 life: the opponent may hold back,
	// and the attack isn't worth finding out.
	healthy := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(11)), newSeat(2, withEliminated())}
	if got, why := homeChoice(t, healthy, doomedBoard(40), doomedMoves(t), nil); !strings.Contains(got, "Pass") {
		t.Errorf("at 11 life: decided %q (%s); 5 power twice is no kill", got, why)
	}
	// Four 6/6s at two blockers get 12 through at 12 life, but only if all
	// four swing: with one kept home it is 6.
	ogres := doomedBoard(6)[:2]
	for i := range 4 {
		ogres = append(ogres, creature(cardID(910+i), 1, "Ogre", 6, 6))
	}
	level := []protocol.PlayerView{newSeat(0, withLife(12)), newSeat(1, withLife(10)), newSeat(2, withEliminated())}
	if got, why := homeChoice(t, level, ogres, doomedMoves(t), nil); !strings.Contains(got, "Pass") {
		t.Errorf("four Ogres at 12 life: decided %q (%s); the kill needs every one of them", got, why)
	}
	low := []protocol.PlayerView{newSeat(0, withLife(6)), newSeat(1, withLife(10)), newSeat(2, withEliminated())}
	if got, why := homeChoice(t, low, ogres, doomedMoves(t), nil); !strings.Contains(got, "Attack") {
		t.Errorf("four Ogres at 6 life: decided %q (%s); three of them still kill", got, why)
	}
	// Another opponent is left: the Hydra may go there.
	two := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1, withLife(10)), newSeat(2)}
	if got, why := homeChoice(t, two, doomedBoard(40), doomedMoves(t), nil); !strings.Contains(got, "Pass") {
		t.Errorf("two opponents: decided %q (%s); want today's pass", got, why)
	}
}

// Below ReserveLife the flat reserve keeps the lone Bear home. Seat 2's 4/4
// is goaded and has seat 1 to attack, so there is nothing to keep it for.
// (These boards come nowhere near killing the bot, so #7284's
// ReserveYieldsToCrackBack would lift the reserve by itself: flatReserve
// turns it off.)
func TestReserveReadsGoad(t *testing.T) {
	seats := []protocol.PlayerView{newSeat(0, withLife(20)), newSeat(1), newSeat(2)}
	moves := []legal.Move{attackMove(t, 0, cardID(1), 1)}
	board := func(opts ...cardOpt) []protocol.CardView {
		return []protocol.CardView{creature(cardID(1), 0, "Bear", 2, 2), creature(cardID(900), 2, "Ogre", 4, 4, opts...)}
	}
	if got, why := homeChoice(t, seats, board(goadedBy(0)), moves, flatReserve); !strings.Contains(got, "Attack") {
		t.Errorf("decided %q (%s); the goaded Ogre can't attack the bot, so the Bear attacks", got, why)
	}
	off := func(c *heuristic.Config) { flatReserve(c); c.ReserveReadsGoad = false }
	if got, why := homeChoice(t, seats, board(goadedBy(0)), moves, off); !strings.Contains(got, "Pass") {
		t.Errorf("switch off: decided %q (%s); want the old pass", got, why)
	}
	// One creature the bot did not goad brings the reserve back.
	both := append(board(goadedBy(0)), creature(cardID(901), 2, "Orc", 3, 3))
	if got, why := homeChoice(t, seats, both, moves, flatReserve); !strings.Contains(got, "Pass") {
		t.Errorf("an ungoaded Orc beside it: decided %q (%s); want the reserve", got, why)
	}
}
