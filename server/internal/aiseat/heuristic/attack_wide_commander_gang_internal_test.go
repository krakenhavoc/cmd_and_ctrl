package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const gontiAttack = "Attack heuristic3 with Gonti, Canny Acquisitor"

// notCommander is in with Gonti read as any creature.
func notCommander(t *testing.T, in aiseat.Input) aiseat.Input {
	t.Helper()
	cards := append(in.View.Battlefield.Cards[:0:0], in.View.Battlefield.Cards...)
	found := false
	for i := range cards {
		if cards[i].Name == "Gonti, Canny Acquisitor" {
			cards[i].IsCommander, found = false, true
		}
	}
	if !found {
		t.Fatal("window changed: no Gonti on the battlefield")
	}
	in.View.Battlefield.Cards = cards
	return in
}

// TestWideSwingSeesTheGangOnItsCommander is #10119's window (seed
// 3260110, otc precons, round 22): Gonti (5/5, flying from Winged Boots,
// cast six times) and Thieving Skydiver at a 6-life seat whose only
// blockers for Gonti are two 4/2 reach Plant Warrior tokens. Both blocked
// it, and it died. The swing read one token chumping it (+4.73); the
// gang that kills it is now in the defender's model, and Gonti stays
// home.
func TestWideSwingSeesTheGangOnItsCommander(t *testing.T) {
	in := loadWindow(t, "10119-gonti-into-plant-warriors")
	if got := decideLabel(t, DefaultConfig(), in); got == gontiAttack {
		t.Errorf("chose %q, into two Plant Warriors that kill it", got)
	}
}

// TestWideCommanderGangLeavesASafeBlocker is the same game's round 18:
// Gonti joined Yuma and Triton Shorestalker at a 7-life seat ("a swing of
// 3, 1 through"), and Zombie, Beast and Lotus Cobra gang-blocked and
// killed it. Perennial Behemoth (2/7) could block Gonti alone and live,
// so the gang doesn't go first (#8497's reason), and the swing is sent
// as before. #10119 keeps this window open.
func TestWideCommanderGangLeavesASafeBlocker(t *testing.T) {
	in := loadWindow(t, "10119-gonti-into-three")
	if got := decideLabel(t, DefaultConfig(), in); got != gontiAttack {
		t.Errorf("chose %q, want %q as before the change", got, gontiAttack)
	}
}

// TestWideSwingGangFirstIsForCommanders: a creature that is no commander
// costs no recast, its death is worth less than the two tokens, and the
// gang stays after the one-to-one blocks, as #8497 has it.
func TestWideSwingGangFirstIsForCommanders(t *testing.T) {
	in := notCommander(t, loadWindow(t, "10119-gonti-into-plant-warriors"))
	if got := decideLabel(t, DefaultConfig(), in); got != gontiAttack {
		t.Errorf("chose %q, want %q as before the change", got, gontiAttack)
	}
}

// TestWideCommanderGangPricesTheTrade prices Gonti's swing alone at
// heuristic3 directly: the gang's two tokens (5.30 each) for Gonti (16.85
// with its recast) leave the swing below zero, where the chump read it at
// +4.70.
func TestWideCommanderGangPricesTheTrade(t *testing.T) {
	in := loadWindow(t, "10119-gonti-into-plant-warriors")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	target := ""
	for i := range in.View.Seats {
		if in.View.Seats[i].Name == "heuristic3" {
			target = in.View.Seats[i].ID
		}
	}
	var def *SeatEval
	for _, o := range st.opps {
		if o.ID == target {
			def = o
		}
	}
	var gonti *protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Name == "Gonti, Canny Acquisitor" {
			gonti = c
		}
	}
	if def == nil || gonti == nil {
		t.Fatal("window changed: want heuristic3 and Gonti")
	}
	if v, _ := p.wideValue(st, def, nil, []*protocol.CardView{gonti}); v > 0 {
		t.Errorf("Gonti's swing alone is worth %+.2f, want below zero", v)
	}
}
