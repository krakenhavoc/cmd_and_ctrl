package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lord_target_order_test.go is Config.LordAnthemTargetOrder (#9787,
// judged121): seed 12110103, round 6. The bot holds Abrade, and an
// opponent has Stridehangar Automaton, a summoning-sick 1/4 whose "Thopters
// you control get +1/+1" pumps four Thopter tokens. Abrade's twelve
// expansion moves are split between its modes, and the destroy-artifact
// mode's six went to the highest in TargetOrder: five Thopters and Solemn
// Simulacrum. The Automaton was never offered, so Abrade took a token.
func TestTheTargetCapKeepsTheLordAheadOfItsThopters(t *testing.T) {
	in := loadTestdataInput(t, "testdata/9787-abrade-beside-stridehangar.json.gz")
	abrade := ownHandCard(t, in, "Abrade")
	order := func(cfg Config) (lord float64, best float64) {
		in := in
		in.Moves = nil
		ord := NewWithConfig(cfg).TargetOrder(in)
		for i := range in.View.Battlefield.Cards {
			c := &in.View.Battlefield.Cards[i]
			v := ord(legal.TargetCandidate{ID: uuid.MustParse(c.InstanceID), Source: uuid.MustParse(abrade.InstanceID)})
			switch c.Name {
			case "Stridehangar Automaton":
				lord = v
			case "Thopter":
				best = max(best, v)
			}
		}
		return lord, best
	}
	off := DefaultConfig()
	off.LordAnthemTargetOrder = false
	if lord, thopter := order(off); lord >= thopter {
		t.Errorf("with the switch off the Automaton (%.2f) already ranks above the best Thopter (%.2f); the test shows no difference", lord, thopter)
	}
	if lord, thopter := order(DefaultConfig()); lord <= thopter {
		t.Errorf("the Automaton ranks %.2f, at or below a Thopter it pumps (%.2f): the cap can still drop it", lord, thopter)
	}
}

func ownHandCard(t *testing.T, in aiseat.Input, name string) *protocol.CardView {
	t.Helper()
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.ID != in.Seat.String() {
			continue
		}
		for j := range s.Hand.Cards {
			if s.Hand.Cards[j].Name == name {
				return &s.Hand.Cards[j]
			}
		}
	}
	t.Fatalf("%s is not in the bot's hand", name)
	return nil
}
