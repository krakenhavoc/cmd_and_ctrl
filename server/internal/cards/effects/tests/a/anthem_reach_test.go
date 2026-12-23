package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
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

// #7498: Ainok Bond-Kin's first strike lists the other creatures its
// controller controls with a +1/+1 counter, and not one that has first
// strike of its own, one with no counter, or an opponent's.
func TestAinokBondKinListsTheCreaturesItGivesFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	kin := effectstest.B21Push(g, me.ID, "Ainok Bond-Kin", "Creature — Dog Soldier", "8a4028cd-6004-4fb0-a044-0bee662a78e1", 2, 1)
	grown := effectstest.B21Push(g, me.ID, "Grown Bear", "Creature — Bear", "", 2, 2)
	striker := effectstest.B21Push(g, me.ID, "Striker", "Creature — Soldier", "", 2, 2)
	effectstest.B21Push(g, me.ID, "Plain Bear", "Creature — Bear", "", 2, 2)
	theirs := effectstest.B21Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			switch c.InstanceID {
			case striker:
				c.Keywords = []string{"first strike"}
				fallthrough
			case kin, grown, theirs:
				if err := g.AddCounterForEffect(c.InstanceID, game.CounterPlusOne, 1); err != nil {
					t.Fatal(err)
				}
			}
		}
	})
	v := protocol.ViewOfGame(g)
	for _, c := range v.Battlefield.Cards {
		if c.InstanceID != kin.String() {
			if len(c.KeywordGrants) != 0 {
				t.Errorf("%s declares keyword grants %+v, want none", c.Name, c.KeywordGrants)
			}
			continue
		}
		if len(c.KeywordGrants) != 1 || c.KeywordGrants[0].Keyword != "first strike" ||
			len(c.KeywordGrants[0].Creatures) != 1 || c.KeywordGrants[0].Creatures[0] != grown.String() {
			t.Errorf("the Bond-Kin's keyword grants = %+v, want first strike on the grown Bear %s alone", c.KeywordGrants, grown)
		}
	}
}
