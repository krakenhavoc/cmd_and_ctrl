package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// The look26 windows: seed 2626201 (curated table 3, develop 0f3e78b84),
// gruul-counters (seat 0) across from orzhov-aristocrats' Mirkwood Bats and
// Smothering Tithe, which took 6 and then 7 of its life over the round
// before (#10034).

func withoutSeenDrainKills() Config {
	c := DefaultConfig()
	c.SeenDrainKills = false
	return c
}

func decideSeen(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label + " (" + d.Reason + ")"
}

// TestTheBatsDrainsReleaseTheBoltInTheBotsMain: round 9, its own main
// phase on 3 life. It cast Grumgully and held the Bolt "for an opponent's
// turn"; now the Bolt goes at the Bats.
func TestTheBatsDrainsReleaseTheBoltInTheBotsMain(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look26-bats-drain-own-main.json.gz")
	if got := decideSeen(t, DefaultConfig(), in); !strings.HasPrefix(got, "Cast Lightning Bolt targeting Mirkwood Bats") {
		t.Fatalf("on: %s, want the Bolt at the Bats", got)
	}
	if got := decideSeen(t, withoutSeenDrainKills(), in); strings.Contains(got, "Lightning Bolt targeting") {
		t.Fatalf("off: %s, want the old play that keeps the Bolt", got)
	}
}

// TestTheBatsDrainsReleaseTheBoltInTheirDraw: round 10, heuristic1's draw
// step, the bot on 3 with the Bats' first drain of the turn to come. It
// held the Bolt; the next three drains killed it.
func TestTheBatsDrainsReleaseTheBoltInTheirDraw(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look26-bats-drain-their-draw.json.gz")
	if got := decideSeen(t, DefaultConfig(), in); !strings.HasPrefix(got, "Cast Lightning Bolt targeting Mirkwood Bats") {
		t.Fatalf("on: %s, want the Bolt at the Bats", got)
	}
	if got := decideSeen(t, withoutSeenDrainKills(), in); !strings.HasPrefix(got, "Pass priority") {
		t.Fatalf("off: %s, want the old hold", got)
	}
}

// TestSeenDrainReadsOnlyThePublicLog: the count comes from the log every
// seat sees. More life left than the Bats took, or the switch off, and
// it doesn't fire; an opponent's hand cards don't enter it.
func TestSeenDrainReadsOnlyThePublicLog(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look26-bats-drain-their-draw.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	bats := ""
	for id, c := range st.bf {
		if c.Name == "Mirkwood Bats" {
			bats = id
		}
	}
	if bats == "" {
		t.Fatal("no Mirkwood Bats in the window")
	}
	if !st.seenDrainLethal(p.cfg, st.bf[bats]) {
		t.Fatalf("the Bats took %d of the bot's %d life: want lethal", st.seenLoss[bats], st.seat.Life)
	}
	if st.seenDrainLethal(withoutSeenDrainKills(), st.bf[bats]) {
		t.Fatal("off: still lethal")
	}
	took := st.seenLoss[bats]
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.Seat == st.seat.Seat {
			s.Life = took + 1
		} else {
			s.Hand.Cards = append(s.Hand.Cards, *st.bf[bats])
		}
	}
	st = p.newState(in)
	if st.seenDrainLethal(p.cfg, st.bf[bats]) {
		t.Fatalf("on %d life against %d taken: want not lethal", took+1, took)
	}
}
