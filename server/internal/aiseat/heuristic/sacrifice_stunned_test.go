package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_stunned_test.go pins Config.SacrificeReadsStun
// (sacrifice_stunned.go, #9595): a stun counter is an untap the
// creature misses, so a sacrifice prices the body it idles.

// stunnedFor taps c and puts n stun counters on it, as The Watcher in the
// Water enters.
func stunnedFor(c protocol.CardView, n int) protocol.CardView {
	c.Tapped = true
	if c.Counters == nil {
		c.Counters = map[string]int{}
	}
	c.Counters["stun"] = n
	return c
}

// The Watcher in the Water entered with nine stun counters: an edict
// takes it before a 3/3 that untaps next turn.
func TestAnEdictTakesTheCreatureStunnedForNineTurns(t *testing.T) {
	watcher := stunnedFor(creature(cardID(1), 0, "The Watcher in the Water", 9, 9), 9)
	lizard := creature(cardID(2), 0, "Frog Lizard", 3, 3)
	in := edict(t, watcher, lizard)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice The Watcher in the Water" {
		t.Errorf("chose %q, want the stunned Watcher", got)
	}
	off := heuristic.DefaultConfig()
	off.SacrificeReadsStun = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "sacrifice Frog Lizard" {
		t.Errorf("SacrificeReadsStun off chose %q, want the old answer", got)
	}
}

// One stun counter idles one untap: a 6/6 that misses a single untap
// is still kept over a 1/1.
func TestAnEdictKeepsABigCreatureStunnedOnce(t *testing.T) {
	big := stunnedFor(creature(cardID(1), 0, "Craw Wurm", 6, 6), 1)
	elf := creature(cardID(2), 0, "Llanowar Elves", 1, 1)
	in := edict(t, big, elf)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "sacrifice Llanowar Elves" {
		t.Errorf("chose %q, want the 1/1", got)
	}
}
