package heuristic

import (
	"strings"
	"testing"
)

const reaperAtInvestigator = "Cemetery Reaper: {2}{B}, {T}: Exile target creature card from a graveyard. Create a 2/2 black Zombie targeting Ethereal Investigator"

// #10145 (judged140, seed 14010402, round 9): Lazav's copy of Ethereal
// Investigator (+8.65) waited for a later window, and Cemetery Reaper's
// exile of the same card (+6.25) was taken, so Lazav had nothing left to
// copy. The window is the strength position, as the decision log
// recorded it.
func TestReaperLeavesLazavsCopyTarget(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-41b81ca6-462-s1.json.gz")
	if got := decideLabel(t, DefaultConfig(), in); got == reaperAtInvestigator {
		t.Errorf("switch on: chose %q, want Lazav's target kept", got)
	}
	off := DefaultConfig()
	off.TakeKeepsHeldGraveyardTarget = false
	// #10204 (sink_over_line.go, under KillSinkFirst) takes the same sink first: off too.
	off.KillSinkFirst = false
	if got := decideLabel(t, off, in); got != reaperAtInvestigator {
		t.Errorf("switch off: chose %q, want the logged Reaper exile", got)
	}
}

// The filter itself: the same graveyard card under a held move worth
// more stops the take; worth less, or another card, or a take without a
// graveyard target, it does not.
func TestTakeTakesHeldGraveyardTarget(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-41b81ca6-462-s1.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	reaper, lazav, other, cast := -1, -1, -1, -1
	for i, m := range in.Moves {
		switch {
		case m.Label == reaperAtInvestigator:
			reaper = i
		case strings.HasPrefix(m.Label, "Lazav, the Multifarious:") && strings.HasSuffix(m.Label, "targeting Ethereal Investigator") && lazav < 0:
			lazav = i
		case strings.HasPrefix(m.Label, "Cast ") && cast < 0:
			cast = i
		}
	}
	if reaper < 0 || lazav < 0 || cast < 0 {
		t.Fatalf("moves not found: reaper %d lazav %d cast %d", reaper, lazav, cast)
	}
	if !p.takeTakesHeldGraveyardTarget(st, in.Moves, reaper, 6.25, []int{-1, lazav, other}, []float64{0, 8.65, 0}) {
		t.Error("the Reaper at 6.25 under Lazav's copy at 8.65: want it dropped")
	}
	if p.takeTakesHeldGraveyardTarget(st, in.Moves, reaper, 9.00, []int{-1, lazav, other}, []float64{0, 8.65, 0}) {
		t.Error("the Reaper at 9.00 is worth more than the held copy: want it taken")
	}
	if p.takeTakesHeldGraveyardTarget(st, in.Moves, cast, 1.00, []int{-1, lazav, other}, []float64{0, 8.65, 0}) {
		t.Error("a cast with no graveyard target: want it left alone")
	}
	if p.takeTakesHeldGraveyardTarget(st, in.Moves, lazav, 8.65, []int{-1, lazav, other}, []float64{0, 8.65, 0}) {
		t.Error("the held move itself is not stopped")
	}
}

// #10145's second half (the judged140 replay of seed 14010402, round 8,
// seq 379): Lazav was a copy of Copy Catchers already, and its row at
// Copy Catchers (+5.95) was taken again, four times in one main phase.
func TestLazavDoesNotCopyWhatItIsAlready(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-7fbc1b8b-379-s1.json.gz")
	if got := decideLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Lazav, the Multifarious:") {
		t.Errorf("switch on: chose %q, want no second copy of Copy Catchers", got)
	}
	off := DefaultConfig()
	off.RefuseSameCopy = false
	if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Lazav, the Multifarious:") {
		t.Errorf("switch off: chose %q, want the logged Lazav copy", got)
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var lazav, catchers string
	for id, c := range st.bf {
		if c.Name == "Lazav, the Multifarious" {
			lazav = id
		}
	}
	for id, c := range st.graveyard {
		if c.Name == "Copy Catchers" {
			catchers = id
		}
	}
	if lazav == "" || catchers == "" {
		t.Fatalf("Lazav %q, Copy Catchers %q", lazav, catchers)
	}
	if !st.copiesAlready(st.bf[lazav], []targetRef{{Kind: "card", ID: catchers}}) {
		t.Error("Lazav as Copy Catchers: want copiesAlready")
	}
	for id, c := range st.graveyard {
		if id != catchers && isCreature(c) && st.copiesAlready(st.bf[lazav], []targetRef{{Kind: "card", ID: id}}) {
			t.Errorf("Lazav as Copy Catchers is no copy of %s", c.Name)
		}
	}
}
