package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_spell_wait_test.go — #9775: an X spell cast for a small X with the
// turn's leftover mana waits for next turn's much more valuable X.

// xWindow is the bot's main phase on lands Forests, the first untapped of
// them untapped, c in hand (with hand), cast for X, and a pass.
func xWindow(t *testing.T, c protocol.CardView, lands, untapped, x int, board []protocol.CardView, hand ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	b := forests(lands, 40)
	for i := untapped; i < len(b); i++ {
		b[i].Tapped = true
	}
	v := earlyBoard(9, append([]protocol.CardView{c}, hand...), append(b, board...))
	m := castMove(t, 0, c.InstanceID, "Cast "+c.Name)
	m.Params = mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand", "x_value": x})
	return v, []legal.Move{passMove(0), m}
}

// experiment is an X sorcery with no declared purpose: priced by its X.
func experiment() protocol.CardView {
	return sorcery(cardID(70), 0, "Epic Experiment", "{X}{G}{G}", nil)
}

// xBallista is a Walking Ballista shape: {X}{X}, enters with X counters.
func xBallista() protocol.CardView {
	c := creature(cardID(71), 0, "Walking Ballista", 0, 0)
	c.TypeLine, c.ManaCost = "Artifact Creature — Construct", "{X}{X}"
	c.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}}}
	return c
}

// Seed 283200, turn 6, seat 3 (bot283): Epic Experiment went for X=1 with
// the three sources Stella Lee left; X=6 was on offer before her. Here: ten
// lands, three untapped, next turn's X is 8.
func TestASmallXSpellWaitsForNextTurnsX(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.XSpellWaits = false })
	for _, tc := range []struct {
		name               string
		card               protocol.CardView
		lands, untapped, x int
	}{
		{"Epic Experiment for X=1 on ten lands", experiment(), 10, 3, 1},
		// Seed 283200, turn 10, seat 1: Walking Ballista for X=1 after
		// Lotus Cobra, with X=6 next turn. Here X=2 with X=8 next turn.
		{"Walking Ballista for X=2 on sixteen lands", xBallista(), 16, 4, 2},
	} {
		v, moves := xWindow(t, tc.card, tc.lands, tc.untapped, tc.x, nil)
		if got := chosen(t, off, v, moves...); got != "Cast "+tc.card.Name {
			t.Fatalf("%s: with the switch off the bot chose %q, want the cast", tc.name, got)
		}
		if got := chosen(t, heuristic.New(), v, moves...); got != "Pass priority" {
			t.Errorf("%s: the bot chose %q, want to hold it for next turn's X", tc.name, got)
		}
	}
}

// An X that next turn barely grows, or the whole X late, is still cast.
func TestAnXSpellNearItsBestXIsStillCast(t *testing.T) {
	for _, tc := range []struct {
		name               string
		card               protocol.CardView
		lands, untapped, x int
	}{
		{"X=1 on three lands", experiment(), 3, 3, 1},
		{"X=3 on five lands", experiment(), 5, 5, 3},
		{"the whole X late", experiment(), 16, 16, 14},
		{"Walking Ballista for X=2 on four lands", xBallista(), 4, 4, 2},
	} {
		v, moves := xWindow(t, tc.card, tc.lands, tc.untapped, tc.x, nil)
		if got := chosen(t, heuristic.New(), v, moves...); got != "Cast "+tc.card.Name {
			t.Errorf("%s: the bot chose %q, want the cast", tc.name, got)
		}
	}
}

// A sweep whose small X already kills the opponents' creatures, and whose
// bigger X kills the bot's own, goes now.
func TestASweepWhoseBiggerXIsWorseIsCastNow(t *testing.T) {
	sweep := sorcery(cardID(72), 0, "Starstorm", "{X}{G}{G}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", AmountIsX: true}})
	board := []protocol.CardView{
		creature(cardID(80), 1, "Goblin", 2, 1), creature(cardID(81), 2, "Elf", 2, 1), creature(cardID(82), 3, "Squire", 2, 1),
		creature(cardID(83), 0, "Dragon", 6, 6), creature(cardID(84), 0, "Wurm", 6, 6),
	}
	v, moves := xWindow(t, sweep, 10, 3, 1, board)
	if got := chosen(t, heuristic.New(), v, moves...); got != "Cast Starstorm" {
		t.Errorf("the bot chose %q, want the sweep at X=1", got)
	}
}
