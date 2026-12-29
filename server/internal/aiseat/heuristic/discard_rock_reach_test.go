package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discard_rock_reach_test.go is #9952's Config.DiscardRockReach on the
// judged window (judged127, seed 12710102, turn 2, seq 182): one Swamp out
// and one in hand, eight cards, and the cleanup discard.

func TestCleanupKeepsTheRockThatBridgesTheHand(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged127-mind-stone-at-two-lands.json.gz")
	got := decideLabel(t, DefaultConfig(), in)
	if !strings.HasPrefix(got, "Discard to hand size: Mycoloth") && !strings.HasPrefix(got, "Discard to hand size: Grothama") {
		t.Errorf("chose %q, want a five-drop three mana away (Mycoloth or Grothama)", got)
	}
	off := DefaultConfig()
	off.DiscardRockReach = false
	if got := decideLabel(t, off, in); got != "Discard to hand size: Mind Stone" {
		t.Errorf("switch off: chose %q, want Mind Stone as logged", got)
	}
}

// The credit is what the rock's mana adds to the rest of the hand: none
// without other nonland cards, and nothing from the switch off.
func TestRockReachKeepReadsTheHand(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged127-mind-stone-at-two-lands.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var rockID string
	for _, h := range st.seatHand() {
		if h.Name == "Mind Stone" {
			rockID = h.InstanceID
		}
	}
	rock := st.mine[rockID]
	if rock == nil {
		t.Fatal("no Mind Stone in hand")
	}
	sources := st.manaSources()
	on := st.rockReachKeep(p.cfg, rock, sources)
	if floor := p.cfg.DiscardLandFloor * wantedRockKeepShare; on <= floor {
		t.Errorf("reach credit %.2f, want above the flat floor %.2f for a hand two to three mana short", on, floor)
	}
	off := p.cfg
	off.DiscardRockReach = false
	if v := st.rockReachKeep(off, rock, sources); v != 0 {
		t.Errorf("switch off: credit %.2f, want 0", v)
	}
	// With every other nonland card gone, the rock brings nothing closer.
	keep := st.seat.Hand.Cards
	st.seat.Hand.Cards = nil
	for _, h := range keep {
		if h.InstanceID == rockID || isLand(&h) {
			st.seat.Hand.Cards = append(st.seat.Hand.Cards, h)
		}
	}
	if v := st.rockReachKeep(p.cfg, rock, sources); v != 0 {
		t.Errorf("rock and lands alone: credit %.2f, want 0", v)
	}
}

// A hand tutor's keep reads the rock's (tutorKeep), and the rock's reach
// reads the hand: with Demonic Tutor in the judged hand the keep still
// returns, and the tutor adds nothing to the rock's credit.
func TestRockReachWithATutorInHand(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged127-mind-stone-at-two-lands.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var rock *protocol.CardView
	for _, h := range st.seatHand() {
		if h.Name == "Mind Stone" {
			rock = st.mine[h.InstanceID]
		}
	}
	if rock == nil {
		t.Fatal("no Mind Stone in hand")
	}
	sources := st.manaSources()
	before := st.rockReachKeep(p.cfg, rock, sources)
	tutor := protocol.CardView{
		InstanceID: "judged127-tutor", Name: "Demonic Tutor", Owner: st.me, Controller: st.me,
		TypeLine: "Sorcery", ManaCost: "{1}{B}", Purpose: &protocol.PurposeView{Tutors: 1},
	}
	st.seat.Hand.Cards = append(st.seat.Hand.Cards, tutor)
	st.mine[tutor.InstanceID] = &st.seat.Hand.Cards[len(st.seat.Hand.Cards)-1]
	if got := st.rockReachKeep(p.cfg, rock, sources); got != before {
		t.Errorf("with a tutor in hand: credit %.2f, want %.2f as without", got, before)
	}
	if v := st.handKeepValue(p.cfg, st.mine[tutor.InstanceID]); v <= 0 {
		t.Errorf("the tutor keeps %.2f, want the best other card's keep", v)
	}
}
