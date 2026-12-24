package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Whose creature's death each kind of row sees, for a row of seat "a".
func TestDeathTriggerRowSees(t *testing.T) {
	src := &protocol.CardView{InstanceID: "src", Controller: "a"}
	for name, c := range map[string]struct {
		pp                protocol.PurposeView
		itself, ally, foe bool
	}{
		"its controller's creatures": {protocol.PurposeView{DeathPayoff: true}, true, true, false},
		"any creature":               {protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true}, true, true, true},
		"another creature":           {protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true}, false, true, true},
		"an opponent's creatures":    {protocol.PurposeView{Fires: "opponent_creature_dies"}, false, false, true},
	} {
		r := deathTriggerRow{src: src, pp: &c.pp}
		ally := &protocol.CardView{InstanceID: "ally", Controller: "a"}
		foe := &protocol.CardView{InstanceID: "foe", Controller: "b"}
		if r.sees(src) != c.itself || r.sees(ally) != c.ally || r.sees(foe) != c.foe {
			t.Errorf("%s: sees itself %v, an ally %v, a foe %v; want %v, %v, %v", name, r.sees(src), r.sees(ally), r.sees(foe), c.itself, c.ally, c.foe)
		}
	}
}
