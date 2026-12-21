package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// uncounterable_test.go is #7027's Config.PriceUncounterable: a counter
// at a spell that can't be countered is not cast.

// 53106 B turn 48: baseline0's Supreme Verdict ("This spell can't be
// countered") would take the bot's board. The bot cast Counterspell,
// Arcane Denial and An Offer You Can't Refuse at it, priced at the sweep
// each would stop. All three did nothing. Here Counterspell stays in hand.
func TestCounterNotCastAtAnUncounterableSpell(t *testing.T) {
	mine := []protocol.CardView{
		creature(cardID(10), 0, "Atraxa, Praetors' Voice", 4, 4, keywords("flying", "vigilance", "deathtouch", "lifelink")),
		creature(cardID(11), 0, "Solemn Simulacrum", 2, 2),
	}
	verdict := opponentWrath()
	verdict.Name = "Supreme Verdict"
	in := threatTable(t, verdict, nil, mine...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Counter it" {
		t.Fatalf("against a counterable wipe of its board the heuristic chose %q, want the counter; the test no longer shows the difference", got)
	}
	in.View.StackItems[0].CantBeCountered = true
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("against a wipe that can't be countered the heuristic chose %q, want to keep Counterspell", got)
	}
	c := heuristic.DefaultConfig()
	c.PriceUncounterable = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "Counter it" {
		t.Errorf("with PriceUncounterable off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
