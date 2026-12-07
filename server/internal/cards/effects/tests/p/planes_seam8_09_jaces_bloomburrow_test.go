package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam8_09_jaces_bloomburrow_test.go — Jace's Bloomburrow (S82 seam
// S8-09, #6479).

var s809JacesBloomburrow = effectstest.PlaneFixture{Oracle: "081b60c7-030e-4f44-a9fb-4f19dab008c1", Name: "Jace's Bloomburrow", TypeLine: "Plane — Bloomburrow"}

func TestS809JacesBloomburrowIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s809JacesBloomburrow)
}

func TestS809JacesBloomburrowPaidCreatureBitesAsItEnters(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g, _ := effectstest.NewPlaneGame(t, s809JacesBloomburrow)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		victim := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 3, 3)
		ogre := effectstest.AvB1Hand(me, game.Card{Name: "Big Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Colors: []string{"R"}, Power: 4, Toughness: 4})
		params := game.CastSpellParams{Strict: true}
		if pay {
			effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}{R}")
			params.OptionalCosts = []int{0}
		} else {
			effectstest.FloatMana(t, g, me, "{C}{C}{R}")
		}
		if err := g.CastSpell(me.ID, ogre, params); err != nil {
			t.Fatalf("cast (pay %v): %v", pay, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(ogre) {
			t.Fatal("the creature did not enter")
		}
		if pay {
			if effectstest.LatestPickTarget(g, me.ID) == nil {
				effectstest.PassPriorityAroundTable(t, g)
			}
			effectstest.AnswerTriggerTargets(t, g, me.ID, victim)
		}
		effectstest.B21SettleStack(t, g)
		g.RunStateChecksForTest()
		if pay && g.Battlefield.Contains(victim) {
			t.Error("paid {3}: the 4-power creature did not bite the 3/3")
		}
		if !pay && !g.Battlefield.Contains(victim) {
			t.Error("unpaid: something bit the 3/3")
		}
	}
}

func TestS809JacesBloomburrowBigCreaturesEvadeLesserPower(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809JacesBloomburrow)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Giant", 4, 4)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 3, 3)
	chump := effectstest.B12Creature(g, opp.ID, "Chump", "Creature — Bear", 3, 3)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 4, 4)
	chump2 := effectstest.B12Creature(g, opp.ID, "Chump Two", "Creature — Bear", 2, 2)
	effectstest.BrAttack(t, g, big, small)
	if err := g.DeclareBlocker(chump, big); err == nil {
		t.Error("a 3-power creature blocked the 4-power attacker")
	}
	if err := g.DeclareBlocker(wall, big); err != nil {
		t.Errorf("equal power may block: %v", err)
	}
	if err := g.DeclareBlocker(chump2, small); err != nil {
		t.Errorf("a creature with power below 4 has no evasion: %v", err)
	}
}

func TestS809JacesBloomburrowChaosMakesOpponentsCreaturesOneOne(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s809JacesBloomburrow)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Giant", 4, 4)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Giant", 5, 5)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := effectstest.EffectivePTOf(t, g, theirs); p != 1 || tt != 1 {
		t.Errorf("the opponent's creature is %d/%d, want 1/1", p, tt)
	}
	if p, tt := effectstest.EffectivePTOf(t, g, mine); p != 4 || tt != 4 {
		t.Errorf("your creature is %d/%d, want 4/4", p, tt)
	}
}
