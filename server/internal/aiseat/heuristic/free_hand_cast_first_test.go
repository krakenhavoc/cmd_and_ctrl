package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Tests for free_hand_cast_first.go (#7974).

// expertiseTable is the bot's main phase with six lands, a 3/3, a sorcery
// that draws by greatest power and frees a spell of mana value `limit`, and
// a 5/5 for {3}{R}{R}.
func expertiseTable(t *testing.T, limit int) aiseat.Input {
	t.Helper()
	exp := sorcery(cardID(20), 0, "Rishkar's Expertise", "{4}{R}{R}",
		&protocol.PurposeView{DrawsCounted: "greatest_power", FreeCastFromHandMaxMV: limit})
	body := creature(cardID(21), 0, "Colossus", 7, 7, func(c *protocol.CardView) { c.ManaCost = "{3}{R}{R}" })
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(exp, body), landPlayed(1)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(6, 0, 100), creature(cardID(1), 0, "Giant", 3, 3))...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, exp.InstanceID, "Cast Expertise"), castMove(t, 0, body.InstanceID, "Cast Colossus"))
}

func TestTheSpellThatFreesACastGoesFirst(t *testing.T) {
	in := expertiseTable(t, 5)
	wantOffNot(t, in, func(c *heuristic.Config) { c.FreeHandCastFirst = false }, "Cast Expertise")
	wantCast(t, in, "Cast Expertise")
	// Mana value 5 is over a cap of 4: the order stays.
	wantCast(t, expertiseTable(t, 4), "Cast Colossus")
}

// expertiseHoldTable is the bot's main phase with six lands, a creature of
// that power, the Expertise (cap `limit`) and the instant `held` in hand.
// The Expertise is the decision; paying for it leaves no mana for `held`.
func expertiseHoldTable(t *testing.T, power, limit int, held protocol.CardView) aiseat.Input {
	t.Helper()
	exp := sorcery(cardID(20), 0, "Rishkar's Expertise", "{4}{R}{R}",
		&protocol.PurposeView{DrawsCounted: "greatest_power", FreeCastFromHandMaxMV: limit})
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(exp, held), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(manaLands(6, 0, 100), creature(cardID(1), 0, "Giant", power, 3))...),
		withTurn(9, 0, "precombat_main"),
	)
	moves := []legal.Move{passMove(0), castMove(t, 0, exp.InstanceID, "Cast Expertise")}
	if held.TargetMode == "" {
		moves = append(moves, castMove(t, 0, held.InstanceID, "Cast "+held.Name))
	}
	return input(0, v, moves...)
}

// wantHeldUp checks that the bot passes to hold name's mana, over a
// decision that is already the Expertise.
func wantHeldUp(t *testing.T, in aiseat.Input, name string, set func(*heuristic.Config)) {
	t.Helper()
	noHold := func(c *heuristic.Config) {
		if set != nil {
			set(c)
		}
		c.HoldUpMana = false
	}
	if d := decideWith(t, in, noHold); moveLabel(in, d) != "Cast Expertise" {
		t.Fatalf("without HoldUpMana the bot chose %q (%s), want the Expertise", moveLabel(in, d), d.Reason)
	}
	d := decideWith(t, in, set)
	if moveLabel(in, d) != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: ") || !strings.Contains(d.Reason, "mana for "+name) {
		t.Errorf("the bot chose %q (%s), want a pass that holds up %s", moveLabel(in, d), d.Reason, name)
	}
}

// The Expertise casts Fact or Fiction free, so no mana is kept for it.
func TestNoManaHeldForWhatTheDecisionCastsFree(t *testing.T) {
	in := expertiseHoldTable(t, 3, 4, redFactOrFiction(cardID(21)))
	wantHeldUp(t, in, "Fact or Fiction", func(c *heuristic.Config) { c.FreeHandCastFirst = false })
	wantCast(t, in, "Cast Expertise")
}

func TestManaStaysHeldForWhatTheDecisionDoesNotFree(t *testing.T) {
	t.Run("above the cap", func(t *testing.T) {
		wantHeldUp(t, expertiseHoldTable(t, 3, 3, redFactOrFiction(cardID(21))), "Fact or Fiction", nil)
	})
	// Cast free there, a counterspell has nothing to counter. CounterValue
	// is raised so that the hold is worth more than the Expertise.
	t.Run("a counterspell", func(t *testing.T) {
		wantHeldUp(t, expertiseHoldTable(t, 2, 4, counterspell(cardID(21))), "Counterspell",
			func(c *heuristic.Config) { c.CounterValue = 8 })
	})
}
