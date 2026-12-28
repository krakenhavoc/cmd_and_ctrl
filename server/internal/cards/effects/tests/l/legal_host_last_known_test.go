package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// CR 704.5m, 704.8: an Aura put into a graveyard because its host can't be
// enchanted by it any more is last known attached to that host, so its
// leaves-the-battlefield ability finds the creature.
func TestALeaveTriggerFindsTheHostItsAuraFellOff(t *testing.T) {
	for _, tc := range []struct{ name, oracle, color, sword string }{
		{"Reality Acid", "232c297d-71b6-429f-99df-39a11dbcea40", "U", attchkFireAndIce},
		{"Parallax Dementia", "6ec7a7fb-0bf9-47fa-af2b-5b13b3af3947", "B", attchkFeastAndFamine},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			bear := effectstest.SeedBear(g, opp.ID)
			aura := attchkAura(g, me.ID, tc.name, tc.oracle, tc.color)
			attchkAttach(t, g, aura, bear)
			attchkSettle(t, g)
			if !effectstest.AttachedTo(t, g, aura, bear) {
				t.Fatal("setup: the Aura is not on the Bear")
			}

			attchkEquip(t, g, opp.ID, "Sword", tc.sword, bear)
			attchkSettle(t, g)

			if !me.Graveyard.Contains(aura) {
				t.Fatal("the Aura is not in its owner's graveyard")
			}
			if effectstest.BattlefieldHas(g, bear) {
				t.Errorf("the Bear outlived %s's leave trigger", tc.name)
			}
		})
	}
}

// Penumbra Umbra's trigger copies the creature it was on.
func TestPenumbraUmbraCopiesTheCreatureItFellOff(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	attchkAttach(t, g, attchkAura(g, me.ID, "Penumbra Umbra", attchkPenumbra, "G"), bear)
	attchkSettle(t, g)
	attchkEquip(t, g, me.ID, "Sword", attchkFeastAndFamine, bear)
	attchkSettle(t, g)
	if n := attchkCountNamed(g, "Bear"); n != 2 {
		t.Errorf("%d Bears, want the creature and its token copy", n)
	}
}

// "Enchant creature you control" follows control of the host both ways: a
// stolen creature drops its old controller's Aura at once, and the thief's as
// the theft wears off in the cleanup step.
func TestEnchantCreatureYouControlFollowsAStolenCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, opp.ID)
	theirs := attchkAura(g, opp.ID, "Penumbra Umbra", attchkPenumbra, "G")
	attchkAttach(t, g, theirs, bear)
	attchkSettle(t, g)

	effectstest.CastCatalogSpell(t, g, "Act of Treason", "Sorcery", "9d08af23-9f4a-4097-9abc-3b17475ab744", effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(theirs) {
		t.Error("their Umbra stayed on a creature they no longer control")
	}

	mine := attchkAura(g, me.ID, "Penumbra Umbra", attchkPenumbra, "G")
	attchkAttach(t, g, mine, bear)
	attchkSettle(t, g)
	if !effectstest.AttachedTo(t, g, mine, bear) {
		t.Fatal("setup: my Umbra is not on the stolen Bear")
	}
	attchkFinishTurn(t, g)
	if !me.Graveyard.Contains(mine) {
		t.Error("my Umbra stayed after the Bear went home")
	}
	if n := attchkCountNamed(g, "Bear"); n != 3 {
		t.Errorf("%d Bears, want the creature and one copy from each Umbra", n)
	}
}
