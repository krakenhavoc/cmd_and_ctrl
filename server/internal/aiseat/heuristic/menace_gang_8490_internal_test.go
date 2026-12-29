package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestMenaceGangJoinsASecondBlocker is #8490: two Oblivion Sowers (5/8)
// each kill Satya (3/5, menace) alone. anchoredGang dropped the one-Sower
// gang for menace and never added the second, so the swing priced Satya
// as unblocked. With Config.MenaceGangJoins the second Sower joins.
func TestMenaceGangJoinsASecondBlocker(t *testing.T) {
	in := loadStrengthInput(t, "bad-attack-3c45c5b7-1303-s1")
	for _, on := range []bool{false, true} {
		p := New()
		st := p.newState(in)
		var satya *protocol.CardView
		var sowers []*protocol.CardView
		var def *SeatEval
		for _, c := range st.bf {
			switch c.Name {
			case "Satya, Aetherflux Genius":
				satya = c
			case "Oblivion Sower":
				sowers = append(sowers, c)
				def = st.evals[c.Controller]
			}
		}
		if satya == nil || len(sowers) != 2 || def == nil {
			t.Fatalf("board: Satya %v, %d Sowers", satya != nil, len(sowers))
		}
		// Satya has menace in the swing (ownPumpedSwing reads the grant).
		menace := p.ownPumpedSwing(st, []*protocol.CardView{satya})[0]
		if !hasKeyword(menace, "menace") {
			t.Fatal("Satya has no menace in the swing")
		}
		gang := p.anchoredGang(st, def, menace, sowers, on, false)
		if on && len(gang) != 2 {
			t.Errorf("on: gang %v, want both Sowers", gang)
		}
		if !on && gang != nil {
			t.Errorf("off: gang %v, want none (the old miss)", gang)
		}
	}
}
