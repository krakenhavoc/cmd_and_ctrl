package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_away_test.go covers Config.CommanderCapCountsTax (#9512):
// removal of an opposing commander whose next cast, tax included, its
// owner can't pay next turn counts the turns it stays away.

func commanderAwayOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CommanderCapCountsTax = false
	return heuristic.NewWithConfig(c)
}

// awayCommander is a 5/5 commander of seat 1's with mana value 4: with
// three earlier casts its next one is ten mana (CR 903.8).
func awayCommander(opts ...cardOpt) protocol.CardView {
	c := creature(cardID(40), 1, "Aurelia, the Law Above", 5, 5, append([]cardOpt{commander()}, opts...)...)
	c.ManaCost = "{2}{R}{W}"
	return c
}

// awayWindow is the bot's own main phase with Murder in hand (a sorcery
// here, so nothing holds it) and seat 1 at ownerLands lands, its
// commander cast casts times, beside picks.
func awayWindow(t *testing.T, casts, ownerLands int, bounce bool, picks ...protocol.CardView) aiseat.Input {
	t.Helper()
	kill := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	kill.TypeLine = "Sorcery"
	answers := []string{"remove"}
	kill.Purpose = &protocol.PurposeView{Answers: &answers, RemovesByBounce: bounce}
	board := lands(3)
	for i := range ownerLands {
		board = append(board, land(cardID(200+i), 1))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)),
		newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(append(board, picks...)...), withTurn(9, 0, "precombat_main"))
	v.Seats[1].CommanderCasts = map[string]int{cardID(40): casts}
	moves := []legal.Move{passMove(0)}
	for _, p := range picks {
		moves = append(moves, castMove(t, 0, kill.InstanceID, "Cast Murder targeting "+p.Name, cardTarget(p.InstanceID)))
	}
	return input(0, v, moves...)
}

func awayBear() protocol.CardView {
	return creature(cardID(31), 1, "Grizzly Bears", 4, 4)
}

const murderAurelia = "Cast Murder targeting Aurelia, the Law Above"

// Three casts in, her next cast is ten mana beside five lands: she is
// gone for three turns, not one, and Murder takes her over a 4/4.
func TestRemovalCountsTheTurnsATaxedCommanderStaysAway(t *testing.T) {
	in := awayWindow(t, 3, 5, false, awayCommander(), awayBear())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != murderAurelia {
		t.Errorf("chose %q, want Aurelia: her owner can't cast her for ten mana next turn", got)
	}
	if got := chose(t, in, decide(t, commanderAwayOff(), in)); got == murderAurelia {
		t.Errorf("with the switch off it chose %q; the test no longer shows the difference", got)
	}
}

// The tax is the owner's problem only when the owner can't pay it: with
// ten lands the same commander comes back next turn, and the cap stands.
func TestRemovalKeepsTheCapWhenTheOwnerCanRecast(t *testing.T) {
	in := awayWindow(t, 3, 10, false, awayCommander(), awayBear())
	on, off := decide(t, heuristic.New(), in), decide(t, commanderAwayOff(), in)
	if on.Index != off.Index || on.Reason != off.Reason {
		t.Errorf("the cast moved from %q (%s) to %q (%s)", chose(t, in, off), off.Reason, chose(t, in, on), on.Reason)
	}
}

// A commander cast once is dear to recast only because it is early: the
// cap stands (judged-152bdc18-352-s2).
func TestRemovalKeepsTheCapOnACommanderCastOnce(t *testing.T) {
	in := awayWindow(t, 1, 2, false, awayCommander(), awayBear())
	on, off := decide(t, heuristic.New(), in), decide(t, commanderAwayOff(), in)
	if on.Index != off.Index || on.Reason != off.Reason {
		t.Errorf("the cast moved from %q (%s) to %q (%s)", chose(t, in, off), off.Reason, chose(t, in, on), on.Reason)
	}
}

// A bounce lets the owner keep the commander in hand and cast it for its
// mana value, untaxed (CR 903.9b): the cap stands.
func TestBounceKeepsTheCommanderCap(t *testing.T) {
	in := awayWindow(t, 3, 5, true, awayCommander(), awayBear())
	on, off := decide(t, heuristic.New(), in), decide(t, commanderAwayOff(), in)
	if on.Index != off.Index || on.Reason != off.Reason {
		t.Errorf("the cast moved from %q (%s) to %q (%s)", chose(t, in, off), off.Reason, chose(t, in, on), on.Reason)
	}
}

// A commander in combat is priced by the combat: a blocker is left to it.
func TestRemovalLeavesABlockingCommanderToTheCombat(t *testing.T) {
	blocker := awayCommander(func(c *protocol.CardView) { c.BlockingTarget = cardID(50) })
	in := awayWindow(t, 3, 5, false, blocker, awayBear())
	on, off := decide(t, heuristic.New(), in), decide(t, commanderAwayOff(), in)
	if on.Index != off.Index || on.Reason != off.Reason {
		t.Errorf("the cast moved from %q (%s) to %q (%s)", chose(t, in, off), off.Reason, chose(t, in, on), on.Reason)
	}
}
