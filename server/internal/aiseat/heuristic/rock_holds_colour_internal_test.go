package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestRockHoldsAColour is #10250: a rock that is the only source of a
// held instant's colour holds it, though the mana left still counts
// enough; a rock whose colour another source also makes does not, and a
// sorcery in hand is not held.
func TestRockHoldsAColour(t *testing.T) {
	sphere := manaW | manaU | manaB
	st := &state{seat: &protocol.PlayerView{Hand: protocol.ZoneView{Cards: []protocol.CardView{
		{Name: "Pongify", TypeLine: "Instant", ManaCost: "{U}"},
	}}}}
	if !st.rockHoldsAColour([]manaUnit{sphere, manaC}, []manaUnit{manaC}) {
		t.Error("Sphere beside Thought Vessel's {C}: want it to hold Pongify's {U}")
	}
	if st.rockHoldsAColour([]manaUnit{sphere, manaU}, []manaUnit{manaU}) {
		t.Error("an Island open beside the Sphere: the Sphere doesn't hold Pongify")
	}
	st.seat.Hand.Cards[0].TypeLine = "Sorcery"
	if st.rockHoldsAColour([]manaUnit{sphere, manaC}, []manaUnit{manaC}) {
		t.Error("a sorcery is not held for the opponents' turns")
	}
}
