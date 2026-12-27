package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A * power or toughness is worked out in every zone (CR 208.2a): Serra
// Avatar is a 40/40 card in its owner's library or graveyard at 40 life.
func serraAvatarCard(owner uuid.UUID) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "Serra Avatar", TypeLine: "Creature — Avatar",
		OracleID: "c363725f-15cf-4955-aaf1-536b1f8daaed", VariableToughness: true,
		Owner: owner, Controller: owner,
	}
}

func TestASearchForASmallCreatureReadsAStarPower(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"Imperial Recruiter", "Creature — Human Advisor", effectstest.ImperialRecruiterOrc},
		{"Recruiter of the Guard", "Creature — Human Soldier", "d521a329-a53a-4962-810a-2abed80df260"},
		{"Calmwater Mentor", "Creature — Merfolk", "eebefab5-1a8f-40d1-989f-0267a101d39d"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			me.Life = 40
			avatar := serraAvatarCard(me.ID)
			me.Library.Cards = []game.Card{avatar}
			effectstest.CastCatalogSpell(t, g, tc.name, tc.typeLine, tc.oracle, nil)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.TakeSearchPrompts(t, g)
			if me.Hand.Contains(avatar.InstanceID) {
				t.Error("found Serra Avatar, a 40/40 at 40 life")
			}
		})
	}
}

// Rootless Yew looks for the opposite.
func TestRootlessYewFindsAStarPowerOfSixOrMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Life = 40
	effectstest.E7Main(t, g)
	avatar := serraAvatarCard(me.ID)
	me.Library.Cards = []game.Card{avatar}
	yew := effectstest.B12Push(g, me.ID, "Rootless Yew", "Creature — Treefolk", "5b1dc298-403d-484d-90dd-e1c9b73e0188", 5, 4)
	effectstest.DestroyNow(t, g, yew)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	if !me.Hand.Contains(avatar.InstanceID) {
		t.Error("did not find Serra Avatar, a 40/40 at 40 life")
	}
}

// Dawn returns creature cards with power 2 or less.
func TestDawnLeavesAStarPowerOverTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Life = 40
	avatar := serraAvatarCard(me.ID)
	small := game.Card{InstanceID: uuid.New(), Name: "Small", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	me.Graveyard.PushTop(avatar)
	me.Graveyard.PushTop(small)
	effectstest.CastCatalogSpell(t, g, "Dawn", "Sorcery", "7bc3f92f-68a2-4934-afc4-89f6d0e8cf98#1", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(avatar.InstanceID) || !me.Hand.Contains(small.InstanceID) {
		t.Errorf("Avatar returned %t, the 2/2 returned %t; want false and true",
			me.Hand.Contains(avatar.InstanceID), me.Hand.Contains(small.InstanceID))
	}
}

// Vesperlark's target is a creature card with power 1 or less in your
// graveyard.
func TestPowerOrLessInAGraveyardReadsAStarPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Life = 40
	effectstest.E7Main(t, g)
	avatar := serraAvatarCard(me.ID)
	small := game.Card{InstanceID: uuid.New(), Name: "Small", TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID}
	me.Graveyard.PushTop(avatar)
	me.Graveyard.PushTop(small)
	lark := effectstest.B12Push(g, me.ID, "Vesperlark", "Creature — Elemental", "b801a701-15ce-4792-a3d7-d632e7bd9f72", 2, 1)
	effectstest.DestroyNow(t, g, lark)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target was asked for")
	}
	if effectstest.HasID(pick.PickTargetCards, avatar.InstanceID) || !effectstest.HasID(pick.PickTargetCards, small.InstanceID) {
		t.Errorf("targets offered = %v, want the 1/1 and not the 40/40 Avatar", pick.PickTargetCards)
	}
}
