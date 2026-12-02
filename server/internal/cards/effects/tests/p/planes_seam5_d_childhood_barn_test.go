package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam5_d_childhood_barn_test.go — The Doctor's Childhood Barn
// (Doctor Who, #5473, S82 GAP5 seams group D).

var seam5ChildhoodBarn = effectstest.PlaneFixture{Oracle: "2a21b90a-7ea7-4090-82ec-359ba8ba1aad", Name: "The Doctor's Childhood Barn", TypeLine: "Plane — Gallifrey"}

func TestSeam5ChildhoodBarnIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, seam5ChildhoodBarn)
}

func TestSeam5ChildhoodBarnCreaturesEnterTapped(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5ChildhoodBarn)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := uuid.New()
	rock := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: rock, Name: "Rock", TypeLine: "Artifact", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	})
	for _, id := range []uuid.UUID{bear, rock} {
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("CastSpell: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !effectstest.IsTapped(g, bear) {
		t.Error("a creature entered untapped")
	}
	if effectstest.IsTapped(g, rock) {
		t.Error("a noncreature artifact entered tapped")
	}
}

func TestSeam5ChildhoodBarnChaosPhasesOutUntilAPlayerPlaneswalks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5ChildhoodBarn)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	b := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, a.ID, "Ogre", "Creature — Ogre", 3, 3)
	relic := effectstest.PushArtifactForTest(g, b.ID, "Relic")
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(ogre) })

	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.IsPhasedOutForEffect(ogre) {
		t.Fatal("a blank roll phased something out")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil && effectstest.HasID(pick.PickTargetCards, mine) {
		t.Error("the planar controller's own permanent is offered")
	}
	effectstest.PickCard(t, g, me.ID, ogre)
	effectstest.PickCard(t, g, me.ID, relic)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.IsPhasedOutForEffect(ogre) || !g.IsPhasedOutForEffect(relic) {
		t.Fatal("the targets did not phase out")
	}
	if g.IsPhasedOutForEffect(mine) {
		t.Error("an untargeted permanent phased out")
	}

	// Through the opponents' untap steps while the Barn stays face up: the
	// next player's turn, then the one after that.
	effectstest.ToNextUpkeep(t, g)
	effectstest.ToNextUpkeep(t, g)
	if !g.IsPhasedOutForEffect(ogre) || !g.IsPhasedOutForEffect(relic) {
		t.Fatal("a permanent phased in while The Doctor's Childhood Barn is face up")
	}

	// Any player's planeswalk phases them in.
	roller := g.Seats[g.Turn.ActiveSeat].ID
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(roller); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if g.IsPhasedOutForEffect(ogre) || g.IsPhasedOutForEffect(relic) {
		t.Fatal("the permanents did not phase in when a player planeswalked")
	}
	if effectstest.IsTapped(g, ogre) {
		t.Error("the targeted creature was not untapped")
	}
	if got := effectstest.ControllerOf(t, g, ogre); got != a.ID {
		t.Errorf("the creature came back under %v, want its controller", got)
	}
}
