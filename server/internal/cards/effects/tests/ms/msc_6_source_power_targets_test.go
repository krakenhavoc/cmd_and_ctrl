package testsms

import (
	"testing"

	"github.com/google/uuid"

	cardsh "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/h"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// msc_6_source_power_targets_test.go — "with mana value less than or equal to his
// power" names the object whose ability it is, not another permanent with the
// same name, and reads it as it last existed once it has left (CR 608.2b,
// CR 608.2h).

type sourcePowerCard struct {
	name, typeLine, oracle string
	cardType               string
	land                   game.ZoneKind // where the target goes when the ability works
}

var sourcePowerCards = []sourcePowerCard{
	{"Helmut Zemo, Mastermind", "Legendary Creature — Human Noble Villain", cardsh.Msc6ZemoOracleID, "Sorcery", ""},
	{"Carmen, Cruel Skymarcher", "Legendary Creature — Vampire Soldier", effectstest.B26CarmenTestOracle, "Creature — Bear", game.ZoneBattlefield},
}

func TestAttackTargetIsBoundByTheAttackersOwnPower(t *testing.T) {
	for _, c := range sourcePowerCards {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			small := effectstest.B12Push(g, me.ID, c.name, c.typeLine, c.oracle, 2, 2)
			// A copy that isn't legendary, so the legend rule leaves both.
			effectstest.B12Push(g, me.ID, c.name, "Creature — Copy", c.oracle, 6, 6)
			two := effectstest.GyCard(me, "Two", c.cardType, "{2}", "")
			five := effectstest.GyCard(me, "Five", c.cardType, "{5}", "")
			effectstest.DeclareAttack(t, g, opp.ID, small)
			p := effectstest.LatestPickTarget(g, me.ID)
			if p == nil {
				t.Fatal("no target prompt")
			}
			if !effectstest.HasID(p.PickTargetCards, two) {
				t.Error("a mana value 2 card was not offered to a 2-power attacker")
			}
			if effectstest.HasID(p.PickTargetCards, five) {
				t.Error("a mana value 5 card was offered to a 2-power attacker: the other one's power was read")
			}
		})
	}
}

func TestAttackTargetIsJudgedByTheDeadAttackersLastPower(t *testing.T) {
	for _, c := range sourcePowerCards {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			attacker := effectstest.B12Push(g, me.ID, c.name, c.typeLine, c.oracle, 3, 3)
			card := effectstest.GyCard(me, "Two", c.cardType, "{2}", "")
			effectstest.DeclareAttack(t, g, opp.ID, attacker)
			effectstest.PickCard(t, g, me.ID, card)
			effectstest.B27Kill(g, attacker)
			effectstest.PassPriorityAroundTable(t, g)
			if c.land != "" {
				if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != c.land {
					t.Error("the ability did nothing after its source died: its last power was 3")
				}
				return
			}
			effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPaidCast, []uuid.UUID{card}...)
		})
	}
}

// "Put a +1/+1 counter on Helmut Zemo" is about the Zemo that attacked: one
// that died and came back in response is a new object (CR 400.7).
func TestZemoBackAsANewObjectGetsNoCounterForTheCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	zemo := effectstest.B12Push(g, me.ID, "Helmut Zemo, Mastermind", "Legendary Creature — Human Noble Villain", cardsh.Msc6ZemoOracleID, 3, 3)
	div := effectstest.GyCard(me, "Divination", "Sorcery", "{2}{U}", effectstest.DivinationOracle)
	effectstest.SeedLibrary(me, "A", "B", "C")
	effectstest.DeclareAttack(t, g, opp.ID, zemo)
	effectstest.PickCard(t, g, me.ID, div)
	effectstest.FlickerInResponse(t, g, zemo)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatForTest(g, me, "UUU")
	if err := msc6ZemoCastFromGraveyard(g, me, div); err != nil {
		t.Fatalf("cast Divination from the graveyard: %v", err)
	}
	effectstest.CastInsideTheResolution(t, g, div)
	if got := effectstest.B18Counters(t, g, zemo, "+1/+1"); got != 0 {
		t.Errorf("the returned Zemo got %d counters: he is a new object", got)
	}
}
