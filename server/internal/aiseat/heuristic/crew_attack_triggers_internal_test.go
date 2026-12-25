package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestCrewAttackTriggersOnce is #8240's judged-5159682b-1255-s2: Rolling
// Hamsphere's crew is taken for its attack trigger's three Hamsters, and
// not paid again while that crew is still on the stack.
func TestCrewAttackTriggersOnce(t *testing.T) {
	const id = "judged-5159682b-1255-s2"
	const crew = "Rolling Hamsphere: Crew 3"
	if got := decideLabel(t, DefaultConfig(), loadStrengthPosition(t, id)); got != crew {
		t.Errorf("chose %q, want %q", got, crew)
	}

	// The same window with its crew already on the stack.
	in := loadStrengthPosition(t, id)
	var src *protocol.CardView
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Rolling Hamsphere" {
			src = c
		}
	}
	if src == nil {
		t.Fatal("no Rolling Hamsphere on the battlefield")
	}
	in.View.StackItems = []protocol.StackItemView{{Kind: "activated", Controller: in.Seat.String(), SourceCardID: src.InstanceID, Label: "Crew 3"}}
	if got := decideLabel(t, DefaultConfig(), in); got == crew {
		t.Errorf("with a crew on the stack: chose %q again", got)
	}

	if BaselineConfig().CrewCountsAttackTriggers {
		t.Error("BaselineConfig turns CrewCountsAttackTriggers on")
	}
}
