package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestUntargetedRemovalIsAWipeHold is #10228 (held_wipe_hold.go): a held
// cast that targets nothing makes a sure hold card at holdRemovalShare of
// its price, with no pick, and a targeted cast is left to the pick rules.
func TestUntargetedRemovalIsAWipeHold(t *testing.T) {
	starstorm := &protocol.CardView{InstanceID: "10000000-0000-0000-0000-000000000030", Name: "Starstorm", TypeLine: "Instant", ManaCost: "{X}{R}{R}"}
	if !untargetedRemovalHold(starstorm, castParams{InstanceID: starstorm.InstanceID, XValue: 4}) {
		t.Error("Starstorm for X=4 targets nothing: want a wipe hold")
	}
	aimed := castParams{InstanceID: starstorm.InstanceID, Targets: []targetRef{{Kind: "card", ID: "10000000-0000-0000-0000-000000000001"}}}
	if untargetedRemovalHold(starstorm, aimed) {
		t.Error("a cast with a card target: want the pick rules, not a wipe hold")
	}
	if untargetedRemovalHold(nil, castParams{}) {
		t.Error("no card: want no wipe hold")
	}
	cost := parseManaCost("{4}{R}{R}", 0)
	h := heldWipeCard(starstorm, cost, 13.84)
	if h.kind != holdSure || h.chance != 1 || h.pick != "" || h.card != starstorm || h.cost.total() != 6 {
		t.Fatalf("hold card %+v, want a sure hold of Starstorm's 6 mana at no pick", h)
	}
	if want := holdRemovalShare * 13.84; h.value != want || h.edgeless != want {
		t.Errorf("hold value %.2f (edgeless %.2f), want %.2f", h.value, h.edgeless, want)
	}
}
