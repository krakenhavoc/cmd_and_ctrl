package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// last_known_source_size_test.go: an ability that reads its own source's
// power or toughness as it resolves reads that object. Once the object has
// left the battlefield it is read as it last existed there (CR 608.2h), and
// it can still deal the damage (CR 113.7a).

const (
	sizeGemini     = "eab4241d-a0d8-4914-85a4-56bc4ff718f2"
	sizeKarplusan  = "d6d84884-4a58-4187-aa5c-20b39b379590"
	sizeBloomburow = "081b60c7-030e-4f44-a9fb-4f19dab008c1"
)

func theTwin(g *game.Game, owner uuid.UUID) (uuid.UUID, bool) {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == "Twin" && c.Controller == owner {
			return c.InstanceID, c.AttackingTarget != uuid.Nil
		}
	}
	return uuid.Nil, false
}

func TestGeminiEngineMakesItsTwinWithItsLastKnownSize(t *testing.T) {
	for _, comesBack := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		engine := effectstest.B12Push(g, me.ID, "Gemini Engine", "Artifact Creature — Construct", sizeGemini, 3, 4)
		effectstest.AddCounters(t, g, engine, game.CounterPlusOne, 2)
		effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
		effectstest.DeclareAttack(t, g, opp.ID, engine)
		effectstest.LockInAttacks(t, g)
		if comesBack {
			effectstest.BounceAndReturnForTest(t, g, engine, me.ID)
		} else {
			effectstest.Destroy(t, g, engine)
		}
		effectstest.PassAndSettleAttackSplit(t, g, me.ID)
		twin, attacking := theTwin(g, me.ID)
		if twin == uuid.Nil {
			t.Errorf("comes back %v: no Twin, want a 5/6", comesBack)
			continue
		}
		if !attacking {
			t.Errorf("comes back %v: the Twin is not attacking", comesBack)
		}
		if p, tough := effectstest.PtOf(t, g, twin); p != 5 || tough != 6 {
			t.Errorf("comes back %v: the Twin is %d/%d, want 5/6", comesBack, p, tough)
		}
	}
}

func TestJacesBloomburrowTheCreatureBitesWithItsLastKnownPower(t *testing.T) {
	for _, comesBack := range []bool{false, true} {
		g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: sizeBloomburow, Name: "Jace's Bloomburrow", TypeLine: "Plane — Bloomburrow"})
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		victim := effectstest.B12Creature(g, opp.ID, "Their Wall", "Creature — Wall", 0, 9)
		ogre := effectstest.AvB1Hand(me, game.Card{Name: "Big Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}", Colors: []string{"R"}, Power: 4, Toughness: 4})
		effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}{R}")
		if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestPickTarget(g, me.ID) == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
		effectstest.AnswerTriggerTargets(t, g, me.ID, victim)
		effectstest.AddCounters(t, g, ogre, game.CounterPlusOne, 1)
		if comesBack {
			effectstest.BounceAndReturnForTest(t, g, ogre, me.ID)
		} else {
			effectstest.Destroy(t, g, ogre)
		}
		effectstest.B21SettleStack(t, g)
		if got := effectstest.DamageOn(t, g, victim); got != 5 {
			t.Errorf("comes back %v: the bite dealt %d, want 5", comesBack, got)
		}
	}
}

// "This creature deals damage equal to its power to target creature. That
// creature deals damage equal to its power to this creature." The first half
// needs no creature on the battlefield; the second has nobody to hit, and a
// card that came back is not "this creature".
func TestMutualDamageStillDealsTheDepartedCreaturesHalf(t *testing.T) {
	for _, comesBack := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		yeti := effectstest.B12Push(g, me.ID, "Karplusan Yeti", "Creature — Yeti", sizeKarplusan, 3, 3)
		foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Giant", 2, 9)
		if err := g.ActivateCatalogAbility(me.ID, yeti, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(foe)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		if comesBack {
			effectstest.BounceAndReturnForTest(t, g, yeti, me.ID)
		} else {
			effectstest.Destroy(t, g, yeti)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.DamageOn(t, g, foe); got != 3 {
			t.Errorf("comes back %v: the target took %d, want 3", comesBack, got)
		}
		if comesBack {
			if got := effectstest.DamageOn(t, g, yeti); got != 0 {
				t.Errorf("the returned Yeti took %d damage, want none", got)
			}
		}
	}
}
