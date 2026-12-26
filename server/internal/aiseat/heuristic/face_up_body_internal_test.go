package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8172 (data89, seed 8989304): a cloaked Hellkite Tyrant was offered
// face up in 32 windows at the flat +1.00 and passed as "nothing worth
// doing". The strength position is #7975's Den Protector end step, with
// the graveyard return switched off so only the body is priced, and the
// card under the face-down permanent replaced by the one under test.
func faceUpPosition(t *testing.T, fu *protocol.FaceUpView) aiseat.Input {
	t.Helper()
	in := loadStrengthPosition(t, "free-value-781de2d1-1708-s2")
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Controller == in.Seat.String() && c.IsFaceDownPermanent() {
			c.FaceUp = fu
			found = true
		}
	}
	if !found {
		t.Fatal("no face-down permanent of the bot's in the position")
	}
	return in
}

func faceUpPick(t *testing.T, in aiseat.Input, cfg Config) string {
	t.Helper()
	cfg.PriceFaceUpReturns = false
	d, err := NewWithConfig(cfg).Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label + " — " + d.Reason
}

func TestFaceUpHellkiteIsTurnedUpAtTheEndStep(t *testing.T) {
	tyrant := &protocol.FaceUpView{Name: "Hellkite Tyrant", TypeLine: "Creature — Dragon", Colors: []string{"R"}, Power: 6, Toughness: 5, Abilities: []string{"flying", "trample"}}
	in := faceUpPosition(t, tyrant)
	if got := faceUpPick(t, in, DefaultConfig()); !strings.HasPrefix(got, "Turn face up") || !strings.Contains(got, "Hellkite Tyrant") {
		t.Errorf("switch on: %s; want the Tyrant turned face up", got)
	}
	off := DefaultConfig()
	off.PriceFaceUpBody = false
	if got := faceUpPick(t, in, off); !strings.HasPrefix(got, "Pass priority") {
		t.Errorf("switch off: %s; want the old pass", got)
	}
}

// Guard: a flip to a body no better than the 2/2 keeps the flat price.
func TestFaceUpToAVanillaTwoTwoKeepsTheFlatPrice(t *testing.T) {
	bear := &protocol.FaceUpView{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2}
	for _, fu := range []*protocol.FaceUpView{bear, nil} {
		in := faceUpPosition(t, fu)
		on := DefaultConfig()
		on.PriceFaceUpReturns = false
		off := on
		off.PriceFaceUpBody = false
		want := map[int]float64{}
		for _, r := range NewWithConfig(off).Rank(t.Context(), in) {
			want[r.Index] = r.Value
		}
		for _, r := range NewWithConfig(on).Rank(t.Context(), in) {
			if want[r.Index] != r.Value {
				t.Errorf("face_up %v, %s: %.2f with the switch, %.2f without", fu, in.Moves[r.Index].Label, r.Value, want[r.Index])
			}
		}
	}
}

// A face-up card that is no creature (a manifested instant) adds nothing.
func TestFaceUpNonCreatureAddsNothing(t *testing.T) {
	c := &protocol.CardView{FaceDown: true, FaceDownKind: "manifested", TypeLine: "Creature", Power: 2, Toughness: 2,
		FaceUp: &protocol.FaceUpView{Name: "Lightning Bolt", TypeLine: "Instant"}}
	p := NewWithConfig(DefaultConfig())
	st := &state{w: p.cfg.Weights}
	if v := p.faceUpBodyValue(st, c); v != 0 {
		t.Errorf("an instant under the back priced %.2f, want 0", v)
	}
}
