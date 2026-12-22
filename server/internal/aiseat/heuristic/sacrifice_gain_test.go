package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_gain_test.go is #6724's Config.DrainCountsSacrificeGain
// (sacrifice_gain.go).

func blindSacrificeGain() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DrainCountsSacrificeGain = false })
}

// carmenTable is judged-521bde34-1496-s3 cut down: the bot's first main
// phase with Teysa Karlov (the commander), Bastion of Remembrance (each
// opponent loses 1 on a death) and Spawning Pit (a noncreature outlet),
// against a seat at life with Carmen, Cruel Skymarcher (1 life for each
// permanent a player sacrifices) and two untapped blockers. withFeeder
// puts Carrion Feeder on the battlefield, sick; otherwise it is in hand.
func carmenTable(t *testing.T, life int, carmen, withFeeder bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	ty := teysa(cardID(1), commander())
	bastion := spell(cardID(2), 0, "Bastion of Remembrance", "{2}{B}")
	bastion.TypeLine = "Enchantment"
	bastion.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 1",
		Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1}}}
	pit := spell(cardID(3), 0, "Spawning Pit", "{2}")
	pit.TypeLine = "Artifact"
	pit.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: Put a charge counter on this artifact",
		SacrificeOutlet: true}}
	pit.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, SacrificeLabel: "a creature"}}
	feed := feeder(cardID(4), 0, sick())
	theirs := []protocol.CardView{
		creature(cardID(20), 1, "Clavileño, First of the Blessed", 2, 2),
		creature(cardID(21), 1, "Cruel Celebrant", 1, 2),
	}
	if carmen {
		c := creature(cardID(22), 1, "Carmen, Cruel Skymarcher", 6, 6, tapped(), keywords("flying"))
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "+1/+1 counter and 1 life",
			Purpose: &protocol.PurposeView{Fires: "opponent_sacrifice", LifeGain: 1}}}
		theirs = append(theirs, c)
	}
	board := append(swamps(3, 40), ty, bastion, pit)
	mine := newSeat(0)
	if withFeeder {
		board = append(board, feed)
	} else {
		mine = newSeat(0, withHand(feed))
	}
	board = append(board, theirs...)
	v := newView([]protocol.PlayerView{mine, newSeat(1, withLife(life)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		sacMove(t, 0, cardID(3), "Spawning Pit: sacrifice Teysa Karlov", cardID(1)),
	}
	if withFeeder {
		moves = append(moves, sacMove(t, 0, cardID(3), "Spawning Pit: sacrifice Carrion Feeder", cardID(4)))
	} else {
		moves = append(moves, castMove(t, 0, cardID(4), "Cast Carrion Feeder"))
	}
	return v, moves
}

// At 2 against Carmen, sacrificing Teysa drains 2 and gives 1 back: the
// seat lives on 1 and the doubler is gone. Carrion Feeder cast and
// sacrificed with Teysa still out nets 1 a death twice: the bot casts it.
// With the switch off it sacrifices Teysa, as the judged window did.
func TestCarmensGainKeepsTeysaForTheDrain(t *testing.T) {
	v, moves := carmenTable(t, 2, true, false)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 {
		t.Fatalf("chose %q (%s), want Carrion Feeder cast for the drain", moves[i].Label, why)
	}
	if !strings.Contains(why, "lethal line") {
		t.Errorf("reason %q does not name the line", why)
	}
	if i, why := decideOn(t, blindSacrificeGain(), v, moves...); i != 1 {
		t.Fatalf("switch off chose %q (%s); the test no longer shows the judged window", moves[i].Label, why)
	}
}

// With the Feeder out, it dies to Spawning Pit before Teysa.
func TestTheFeederDiesToThePitBeforeTeysa(t *testing.T) {
	v, moves := carmenTable(t, 2, true, true)
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "drain kill") {
		t.Fatalf("chose %q (%s), want Carrion Feeder sacrificed for the drain", moves[i].Label, why)
	}
	if i, why := decideOn(t, blindSacrificeGain(), v, moves...); i == 2 {
		t.Fatalf("switch off chose %q (%s); the test no longer shows the outlet rule", moves[i].Label, why)
	}
}

// At 3 against Carmen two deaths net 2: no drain sacrifice. Without
// Carmen at 2, Teysa's own death still drains the seat out, as before.
func TestCarmensGainIsCountedBothWays(t *testing.T) {
	v, moves := carmenTable(t, 3, true, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("at 3 against Carmen chose %q (%s), want no drain sacrifice", moves[i].Label, why)
	}
	v, moves = carmenTable(t, 2, false, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); !strings.Contains(why, "drain kill") && !strings.Contains(why, "lethal line") {
		t.Errorf("at 2 without Carmen chose %q (%s), want the drain kill", moves[i].Label, why)
	}
}
