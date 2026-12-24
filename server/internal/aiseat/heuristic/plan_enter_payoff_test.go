package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plan_enter_payoff_test.go — #7589: the turn plan casts a creature-enter
// payoff before the creature it pays on (seed 7740606, turn 22: Goblin
// Rabblemaster, then Impact Tremors).

func impactTremors(id string) protocol.CardView {
	c := enchantment(id, 0, "Impact Tremors", "{1}{R}")
	c.Colors = []string{"R"}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent",
		Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 1}}}}
	return c
}

func enterPayoffView(hand ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(mountains(5, 40)...), withTurn(22, 0, "precombat_main"))
}

func TestImpactTremorsGoesBeforeTheGoblin(t *testing.T) {
	gob := devCreature(cardID(1), "Goblin Rabblemaster", "{2}{R}", 2, 2)
	v := enterPayoffView(gob, impactTremors(cardID(2)))
	moves := []legal.Move{passMove(0),
		stampedCast(t, cardID(1), "Cast Goblin Rabblemaster", "{2}{R}"),
		stampedCast(t, cardID(2), "Cast Impact Tremors", "{1}{R}"),
	}
	off := withoutPlanSwitch(func(c *heuristic.Config) { c.PlanEnterPayoffsFirst = false })
	if i, why := decideOn(t, off, v, moves...); i != 1 || !strings.Contains(why, "plan: Goblin Rabblemaster → Impact Tremors") {
		t.Fatalf("switch off: chose %q (%s); this board no longer shows the problem", moves[i].Label, why)
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "plan: Impact Tremors → Goblin Rabblemaster") {
		t.Fatalf("chose %q (%s), want Impact Tremors first", moves[i].Label, why)
	}
}

// With mana for only one of the two there is no plan to order, and the
// window's pick is the one it was.
func TestEnterPayoffWithManaForOne(t *testing.T) {
	gob := devCreature(cardID(3), "Goblin Rabblemaster", "{2}{R}", 2, 2)
	v := enterPayoffView(gob, impactTremors(cardID(2)))
	v.Battlefield.Cards = v.Battlefield.Cards[:3]
	v.Battlefield.Count = 3
	moves := []legal.Move{passMove(0),
		stampedCast(t, cardID(3), "Cast Goblin Rabblemaster", "{2}{R}"),
		stampedCast(t, cardID(2), "Cast Impact Tremors", "{1}{R}"),
	}
	on, _ := decideOn(t, heuristic.New(), v, moves...)
	off, _ := decideOn(t, withoutPlanSwitch(func(c *heuristic.Config) { c.PlanEnterPayoffsFirst = false }), v, moves...)
	if on != off {
		t.Errorf("three mana pays for one of the two: chose %q, want %q as with the switch off", moves[on].Label, moves[off].Label)
	}
}

func withoutPlanSwitch(edit func(*heuristic.Config)) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	edit(&cfg)
	return heuristic.NewWithConfig(cfg)
}

func TestPlanEnterPayoffsFirstIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PlanEnterPayoffsFirst || heuristic.BaselineConfig().PlanEnterPayoffsFirst {
		t.Error("PlanEnterPayoffsFirst: want on in DefaultConfig, off in BaselineConfig")
	}
}
