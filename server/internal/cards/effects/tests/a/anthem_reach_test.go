package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// anthem_reach_test.go — #7214, ADR 0242: a declared anthem's reach on
// the wire. Chief of the Foundry's "other artifact creatures you control
// get +1/+1" lists the artifact creatures its controller controls, not
// itself, not a non-artifact creature and not an opponent's.
func TestChiefOfTheFoundryListsTheCreaturesItPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	chief := effectstest.B21Push(g, me.ID, "Chief of the Foundry", "Artifact Creature — Construct", effectstest.B27ChiefOfTheFoundryOracle, 2, 3)
	myr := effectstest.B21Push(g, me.ID, "Myr", "Artifact Creature — Myr", "", 1, 1)
	bear := effectstest.B21Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	theirs := effectstest.B21Push(g, opp.ID, "Their Myr", "Artifact Creature — Myr", "", 1, 1)
	if effectstest.EffectivePower(t, g, myr) != 2 {
		t.Fatal("the Chief does not pump the Myr; the test shows nothing")
	}
	v := protocol.ViewOfGame(g)
	var found bool
	for _, c := range v.Battlefield.Cards {
		switch c.InstanceID {
		case chief.String():
			found = true
			if len(c.Anthems) != 1 {
				t.Fatalf("the Chief's anthems = %+v, want one", c.Anthems)
			}
			a := c.Anthems[0]
			if a.Power != 1 || a.Toughness != 1 || len(a.Creatures) != 1 || a.Creatures[0] != myr.String() {
				t.Errorf("the Chief's anthem = %+v, want +1/+1 reaching the Myr %s alone (not the Chief, the Bear %s or their Myr %s)", a, myr, bear, theirs)
			}
		case myr.String(), bear.String(), theirs.String():
			if len(c.Anthems) != 0 {
				t.Errorf("%s declares anthems %+v, want none", c.Name, c.Anthems)
			}
		}
	}
	if !found {
		t.Fatal("the Chief is not in the view")
	}
}
