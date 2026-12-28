package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_wipe_test.go is #9262's Config.ShieldHoldReadsSeenWipe and
// Config.CastReadsSeenWipe (seen_wipe.go): the shield hold and a
// creature's cast read a Wrath of God the bot's seat has been shown in an
// opponent's hand.

// seenWrath is a Wrath of God in seat controller's hand, known to the bot
// when known is set.
func seenWrath(id string, controller int, known bool) protocol.CardView {
	c, _ := wrath(controller, id)
	// The view drops an unseen hand card; a test that keeps one keeps its
	// name too, to show it is still not read.
	c.KnownByYou = known
	return c
}

// seenWipePlains is n Plains for seat controller.
func seenWipePlains(n, controller, from int) []protocol.CardView {
	out := manaLands(n, controller, from)
	for i := range out {
		out[i].Name, out[i].TypeLine = "Plains", "Basic Land — Plains"
		out[i].ManaAbilities[0].Produced = "{W}"
	}
	return out
}

// seenWipeTable is the bot's first main phase with three Mountains and a
// Centaur ({2}{R}, 3/3) in hand against three opponents. Seat 1 has
// plainsN Plains and the hand given; seats 2 and 3 hold one unseen card
// each. hold, when set, joins the bot's hand; board goes on the bot's
// side.
func seenWipeTable(t *testing.T, plainsN int, oppHand []protocol.CardView, oppCount int, hold *protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	body := creature(cardID(21), 0, "Centaur", 3, 3, func(c *protocol.CardView) { c.ManaCost = "{2}{R}" })
	hand := []protocol.CardView{body}
	if hold != nil {
		hand = append(hand, *hold)
	}
	opp := newSeat(1)
	opp.Hand = protocol.ZoneView{Kind: "hand", Owner: opp.ID, Count: oppCount, Cards: oppHand}
	bf := append(append(board, manaLands(3, 0, 100)...), seenWipePlains(plainsN, 1, 300)...)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(hand...), withLife(40)),
			opp, newSeat(2, withHandCount(1)), newSeat(3, withHandCount(1)),
		},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"),
	)
	moves := []legal.Move{passMove(0), castMove(t, 0, body.InstanceID, "Cast Centaur")}
	if hold != nil {
		moves = append(moves, castMove(t, 0, hold.InstanceID, "Cast "+hold.Name))
	}
	return input(0, v, moves...)
}

func seenWipePolicy(shield, cast bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.ShieldHoldReadsSeenWipe = shield
	c.CastReadsSeenWipe = cast
	return heuristic.NewWithConfig(c)
}

// A Centaur is not cast into a Wrath the bot has seen and its holder's
// four Plains pay for; with three Plains, or the Wrath unseen, it is.
func TestCreatureWaitsOutASeenWipe(t *testing.T) {
	for _, tc := range []struct {
		name    string
		plains  int
		known   bool
		on, off string
	}{
		{"seen Wrath, four Plains", 4, true, "", "Cast Centaur"},
		{"seen Wrath, three Plains: it can't be paid next turn", 3, true, "Cast Centaur", "Cast Centaur"},
		{"the Wrath not seen", 4, false, "Cast Centaur", "Cast Centaur"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := seenWipeTable(t, tc.plains, []protocol.CardView{seenWrath(cardID(30), 1, tc.known)}, 3, nil)
			d := decide(t, seenWipePolicy(true, true), in)
			if got := chose(t, in, d); !matches(got, tc.on) {
				t.Errorf("on: chose %q (%s), want %q", got, d.Reason, orPass(tc.on))
			} else {
				t.Logf("on: %q (%s)", got, d.Reason)
			}
			off := decide(t, seenWipePolicy(true, false), in)
			if got := chose(t, in, off); !matches(got, tc.off) {
				t.Errorf("off: chose %q (%s), want %q", got, off.Reason, orPass(tc.off))
			}
		})
	}
}

// With an Angel and a Dragon on the bot's side and Teferi's Protection in
// hand, a seen Wrath keeps the shield's three mana open over the Centaur:
// the flat chance (one opponent with three cards) did not.
func TestShieldHoldReadsASeenWipe(t *testing.T) {
	board := []protocol.CardView{
		creature(cardID(1), 0, "Dragon", 6, 6),
		creature(cardID(2), 0, "Angel", 4, 4),
	}
	tp := shield(cardID(20))
	in := seenWipeTable(t, 4, []protocol.CardView{seenWrath(cardID(30), 1, true)}, 3, &tp, board...)
	// CastReadsSeenWipe off: only the hold's read is measured here.
	d := decide(t, seenWipePolicy(true, false), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 3 mana for Teferi's Protection") {
		t.Errorf("on: chose %q (%q), want a pass that holds up the shield", got, d.Reason)
	}
	off := decide(t, seenWipePolicy(false, false), in)
	if got := chose(t, in, off); got != "Cast Centaur" {
		t.Errorf("off: chose %q (%q), want the Centaur (the test shows nothing)", got, off.Reason)
	}
}

// A hand of four the bot has seen three cards of, none a wipe, holds one
// unseen card: under holdWipeHand, so no wipe chance; with the switch off
// the four cards still read as one.
func TestShieldHoldDropsAHandSeenWithoutAWipe(t *testing.T) {
	board := []protocol.CardView{
		creature(cardID(1), 0, "Dragon", 6, 6),
		creature(cardID(2), 0, "Angel", 4, 4),
		creature(cardID(3), 0, "Wurm", 7, 7),
		creature(cardID(4), 0, "Sphinx", 5, 5),
	}
	seen := []protocol.CardView{
		creature(cardID(31), 1, "Bear", 2, 2),
		creature(cardID(32), 1, "Elk", 3, 3),
		spell(cardID(33), 1, "Shock", "{R}"),
	}
	tp := shield(cardID(20))
	in := seenWipeTable(t, 4, seen, 4, &tp, board...)
	on := decide(t, seenWipePolicy(true, true), in)
	off := decide(t, seenWipePolicy(false, true), in)
	t.Logf("on: %q (%s); off: %q (%s)", chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	if got := chose(t, in, on); got != "Cast Centaur" {
		t.Errorf("on: chose %q (%q), want the Centaur: no wipe is left to fear", got, on.Reason)
	}
	if got := chose(t, in, off); got != "Pass priority" {
		t.Errorf("off: chose %q (%q), want the hold on the flat chance (the test shows nothing)", got, off.Reason)
	}
}
