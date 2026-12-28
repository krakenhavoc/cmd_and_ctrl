package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8989 (data131, seed 13110401 turn 5): Zimone's landfall manifested a
// Walking Ballista, and the bot turned the 2/2 up for X=0 at the flat
// +1.00. Turning face up adds no counters (CR 708.8), so the 0/0 died
// to CR 704.5f. The position is that window as the decision log
// recorded it: a pass and the flip.
func TestBallistaIsNotTurnedFaceUpIntoAZeroZero(t *testing.T) {
	in := loadTestdataInput(t, "testdata/data131-ballista-face-up.json.gz")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("switch on: chose %q, want to keep the 2/2", got)
	}
	off := DefaultConfig()
	off.FaceUpDeathIsLoss = false
	if got := decideLabel(t, off, in); !strings.HasPrefix(got, "Turn face up") {
		t.Errorf("switch off: chose %q, want the logged flip", got)
	}
}

// flipValue is the turn_face_up move's price in in under cfg.
func flipValue(t *testing.T, in aiseat.Input, cfg Config) (float64, string) {
	t.Helper()
	for _, r := range NewWithConfig(cfg).Rank(t.Context(), in) {
		if strings.HasPrefix(in.Moves[r.Index].Label, "Turn face up") {
			return r.Value, r.Reason
		}
	}
	t.Fatal("no turn_face_up move in the position")
	return 0, ""
}

// Guards: a `*` toughness is the importer's stand-in, and a body that
// lives keeps #8172's price. Both read the same with the switch off.
func TestFaceUpDeathGuards(t *testing.T) {
	for _, fu := range []*protocol.FaceUpView{
		{Name: "Tarmogoyf", TypeLine: "Creature — Lhurgoyf", Colors: []string{"G"}, VariableToughness: true},
		{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2},
		{Name: "Hellkite Tyrant", TypeLine: "Creature — Dragon", Colors: []string{"R"}, Power: 6, Toughness: 5},
		{Name: "Lightning Bolt", TypeLine: "Instant"},
	} {
		in := faceUpPosition(t, fu)
		on := DefaultConfig()
		on.PriceFaceUpReturns = false
		off := on
		off.FaceUpDeathIsLoss = false
		von, _ := flipValue(t, in, on)
		voff, _ := flipValue(t, in, off)
		if von != voff {
			t.Errorf("%s: %.2f with the switch, %.2f without", fu.Name, von, voff)
		}
	}
	// And the same Den Protector position with a real 0/0 underneath:
	// its flips are megamorph, whose +1/+1 counter (CR 702.37b) keeps a
	// 1/1, so the price holds; read as a plain morph, the 0/0 dies.
	in := faceUpPosition(t, &protocol.FaceUpView{Name: "Walking Ballista", TypeLine: "Artifact Creature — Construct"})
	on := DefaultConfig()
	on.PriceFaceUpReturns = false
	off := on
	off.FaceUpDeathIsLoss = false
	von, _ := flipValue(t, in, on)
	voff, _ := flipValue(t, in, off)
	if von != voff || von <= 0 {
		t.Errorf("Walking Ballista megamorphed: %.2f with the switch, %.2f without; want the same, above zero", von, voff)
	}
	p := NewWithConfig(on)
	for _, c := range in.View.Battlefield.Cards {
		if c.Controller == in.Seat.String() && c.IsFaceDownPermanent() {
			if !p.faceUpDies(&c, false) {
				t.Error("a 0/0 turned up without megamorph's counter reads as living")
			}
			if p.faceUpDies(&c, true) {
				t.Error("megamorph's counter does not keep the 0/0 alive")
			}
		}
	}
}
