package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seen_fog_test.go is #9262's Config.AttackReadsSeenFog (seen_fog.go): no
// all-in swing at a seat is a kill when the bot has seen a fog in that
// seat's hand that its open mana pays for.

// holyDay is a Holy Day ({W}, prevent all combat damage this turn) in
// seat controller's hand, known to the bot when known is set.
func holyDay(id string, controller int, known bool) protocol.CardView {
	c := spell(id, controller, "Holy Day", "{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent"}}
	c.KnownByYou = known
	return c
}

// seenFogTable is the bot's declare attackers step at 8 life with a 6/6
// and a 2/2 against seat 1 at 7 life with no creatures and a Plains
// (open unless tapped), and seat 2, whose two 4/4s can swing back for
// the bot's life. Seat 1's hand is the cards given.
func seenFogTable(t *testing.T, tapped, giantIn bool, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	pl := seenWipePlains(1, 1, 300)
	pl[0].Tapped = tapped
	opp := newSeat(1, withLife(7))
	opp.Hand = protocol.ZoneView{Kind: "hand", Owner: opp.ID, Count: 2, Cards: hand}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(8)), opp, newSeat(2, withHandCount(2))},
		withBattlefield(append([]protocol.CardView{
			creature(cardID(10), 0, "Giant", 6, 6, func(c *protocol.CardView) {
				if giantIn {
					c.AttackingTarget, c.Tapped = seatID(1).String(), true
				}
			}),
			creature(cardID(11), 0, "Bear", 2, 2),
			creature(cardID(20), 2, "Ogre", 4, 4),
			creature(cardID(21), 2, "Troll", 4, 4),
		}, pl...)...),
		withTurn(9, 0, "declare_attackers"),
	)
	if giantIn {
		return input(0, v, passMove(0), attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(11), 2))
	}
	return input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(11), 1),
		attackMove(t, 0, cardID(10), 2), attackMove(t, 0, cardID(11), 2))
}

func seenFogPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.AttackReadsSeenFog = on
	return heuristic.NewWithConfig(c)
}

// With the Giant declared at seat 1, the Bear joins the all-in kill unless
// the bot has seen a Holy Day there with a Plains open: then it stays home
// against seat 2's crack-back. A tapped Plains or an unseen Holy Day
// leaves the kill as it was.
func TestKillSwingReadsASeenFog(t *testing.T) {
	const bear = "Attack Seat1 with " + "10000000-0000-0000-0000-000000000011"
	for _, tc := range []struct {
		name    string
		tapped  bool
		known   bool
		on, off string // "" is the pass
	}{
		{"seen Holy Day, Plains open", false, true, "", bear},
		{"seen Holy Day, Plains tapped", true, true, bear, bear},
		{"Holy Day not seen", false, false, bear, bear},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := seenFogTable(t, tc.tapped, true, holyDay(cardID(40), 1, tc.known))
			on := decide(t, seenFogPolicy(true), in)
			if got := chose(t, in, on); !matches(got, tc.on) {
				t.Errorf("on: chose %q (%s), want %q", got, on.Reason, orPass(tc.on))
			}
			off := decide(t, seenFogPolicy(false), in)
			if got := chose(t, in, off); !matches(got, tc.off) {
				t.Errorf("off: chose %q (%s), want %q", got, off.Reason, orPass(tc.off))
			}
			// The first declaration is no "all-in for the kill" into the
			// open fog.
			first := seenFogTable(t, tc.tapped, false, holyDay(cardID(40), 1, tc.known))
			d := decide(t, seenFogPolicy(true), first)
			if all := strings.Contains(d.Reason, "all-in for the kill"); all == (tc.on == "") {
				t.Errorf("first declaration: %q (%s)", chose(t, first, d), d.Reason)
			}
		})
	}
}
