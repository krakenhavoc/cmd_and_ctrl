package heuristic

import (
	"context"
	"strings"
	"testing"
)

// TestYumaKeepsTheBasicsItsBattleLandNeeds pins #7911's
// judged-22173c63-1664-s3: Yuma's "sacrifice a land" with Forest and
// Mountain the only basics and Canopy Vista in hand gives up a dual or
// Command Tower, not a basic.
func TestYumaKeepsTheBasicsItsBattleLandNeeds(t *testing.T) {
	in := loadStrengthPosition(t, "judged-22173c63-1664-s3")
	pick := func(cfg Config) string {
		d, err := NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		return in.Moves[d.Index].Label
	}
	got := pick(DefaultConfig())
	if strings.HasSuffix(got, "choose Forest") || strings.HasSuffix(got, "choose Mountain") || strings.HasSuffix(got, "choose nothing") {
		t.Errorf("switch on: %q, want a dual or Command Tower given up", got)
	}
	off := DefaultConfig()
	off.LandGiveUpKeepsEntry = false
	if got := pick(off); !strings.HasSuffix(got, "choose Forest") {
		t.Errorf("switch off: %q, want the old Forest (the test no longer shows the difference)", got)
	}
}

// TestAGiveUpThatChangesNoEntryCostsNothing: the guard. Sunpetal Grove
// is no basic, so giving it up leaves Canopy Vista's two basics; and with
// no land in hand nothing is priced.
func TestAGiveUpThatChangesNoEntryCostsNothing(t *testing.T) {
	in := loadStrengthPosition(t, "judged-22173c63-1664-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	var forest, grove string
	for id, c := range st.bf {
		if c.Controller != st.me {
			continue
		}
		switch c.Name {
		case "Forest":
			forest = id
		case "Sunpetal Grove":
			grove = id
		}
	}
	if v := p.landGiveUpEntryCost(st, st.bf[forest]); v != landGiveUpEntryPrice {
		t.Errorf("the Forest costs %.2f, want %.2f: the Vista would enter tapped", v, landGiveUpEntryPrice)
	}
	if v := p.landGiveUpEntryCost(st, st.bf[grove]); v != 0 {
		t.Errorf("Sunpetal Grove costs %.2f, want 0: two basics stay", v)
	}
	hand := st.seat.Hand.Cards[:0:0]
	for _, c := range st.seat.Hand.Cards {
		if !isLand(&c) {
			hand = append(hand, c)
		}
	}
	st.seat.Hand.Cards = hand
	if v := p.landGiveUpEntryCost(st, st.bf[forest]); v != 0 {
		t.Errorf("no land in hand: the Forest costs %.2f, want 0", v)
	}
}
