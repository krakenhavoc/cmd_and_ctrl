package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_math_8089_test.go — #8089: Math is for Blockers'
// "whenever a nontoken creature attacks, exile it. Return it ... at the
// beginning of that player's next declare attackers step" was a closure,
// so two attackers, or one beside Goldspan Dragon's Treasure, asked the
// planar controller to order exiles that each touch only their own
// creature (trig51 saw 6 such prompts, seed 5151204 T5–T10).

var mathPlane = effectstest.PlaneFixture{Oracle: "22463f1b-4331-4200-bf11-49a5a2cdc9b3", Name: "Math is for Blockers (Plane)", TypeLine: "Plane — Secret Lair"}

const (
	goldspanDragonOracle    = "716b3ea2-45b7-4a8f-af72-de7f4e510eff"
	operationsOfficerOracle = "c8ed45e6-ae4f-4c44-9f73-45793f30acd6"
	moonriseClericOracle    = "d8067f42-68c0-42da-a1d6-859953939555"
)

func mathTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, mathPlane)
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	return g, g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
}

func TestMathIsForBlockersExilesDoNotAsk(t *testing.T) {
	for _, c := range []struct {
		name      string
		attackers func(g *game.Game, me *game.Player) []game.Card
		life      int
	}{
		{"two nontoken attackers", func(g *game.Game, me *game.Player) []game.Card {
			return []game.Card{
				{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
				{Name: "Wolf", TypeLine: "Creature — Wolf", Power: 2, Toughness: 2},
			}
		}, 0},
		{"Moonrise Cleric's gain beside a Bear", func(g *game.Game, me *game.Player) []game.Card {
			return []game.Card{
				{Name: "Moonrise Cleric", TypeLine: "Creature — Human Cleric", OracleID: moonriseClericOracle, Power: 2, Toughness: 3},
				{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
			}
		}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, me, opp := mathTable(t)
			var ids []game.Card
			for _, card := range c.attackers(g, me) {
				id := effectstest.ApaPush(g, me.ID, me.ID, card)
				ids = append(ids, game.Card{InstanceID: id})
			}
			life := me.Life
			effectstest.DeclareAttack(t, g, opp.ID, ids[0].InstanceID, ids[1].InstanceID)
			if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			for range 4 {
				effectstest.PassPriorityAroundTable(t, g)
			}
			for _, a := range ids {
				if !g.Exile.Contains(a.InstanceID) || g.Battlefield.Contains(a.InstanceID) {
					t.Errorf("attacker %v was not exiled", a.InstanceID)
				}
			}
			if me.Life != life+c.life {
				t.Errorf("life %d → %d, want %+d", life, me.Life, c.life)
			}
		})
	}
}

// Operations Officer's counter goes on the creature Math exiles, so the
// two items tie on it; and exiling Goldspan Dragon takes away the mana
// ability its static gives the Treasure its own trigger makes, which the
// check reads as a change to the rules. Both still ask.
func TestMathIsForBlockersStillAsksWhereTheOrderCanShow(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Operations Officer", operationsOfficerOracle},
		{"Goldspan Dragon", goldspanDragonOracle},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, me, opp := mathTable(t)
			a := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: c.name, TypeLine: "Creature", OracleID: c.oracle, Power: 2, Toughness: 2})
			effectstest.DeclareAttack(t, g, opp.ID, a)
			ch := effectstest.TriggerOrderPromptFor(g, me.ID)
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			t.Logf("%q", ch.TriggerOrderWhy)
		})
	}
}
