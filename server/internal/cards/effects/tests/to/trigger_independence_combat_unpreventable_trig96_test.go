package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_combat_unpreventable_trig96_test.go — a "combat
// damage can't be prevented" static anywhere on the board made every
// batch ask, "Questing Beast could change how these triggers resolve"
// (two Coruscation Mage pings on an Oathbreaker table, #8682). No
// triggered ability deals combat damage: combat damage is dealt only in
// the combat damage step, by attacking and blocking creatures, and the
// damage a resolving trigger deals is noncombat. So a static limited to
// combat damage can't change how any item of a batch resolves. "Damage
// can't be prevented" with no such limit still makes the board opaque.

const (
	questingBeastOracleTrig96      = "b685757b-521e-4353-a233-97052359723d"
	frenziedBalothOracleTrig96     = "6a4ef075-9254-4d36-9572-622833fae54e"
	leylinePunishmentOracleTrig96  = "5eecbb84-0481-45c9-a138-c7faed6846ad"
	kessigFlamebreatherOracleT96   = "eadd9559-6dcb-4b96-8c95-58abddd0e120"
	guttersnipeFlamebreatherT96Ora = "c6bdaf76-6a03-4695-9c4b-f040e73435af"
)

// pingsBesideAnOpponents casts an instant with Kessig Flamebreather and
// Guttersnipe in play and an opponent's permanent named by oracle, and
// returns the order prompt the batch opens, if any, and how much life
// the opponent lost.
func pingsBesideAnOpponents(t *testing.T, name, typeLine, oracle string) (*game.PendingChoice, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Kessig Flamebreather", "Creature — Human Shaman", kessigFlamebreatherOracleT96, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", guttersnipeFlamebreatherT96Ora, false)
	effectstest.PushCatalogPermanent(g, opp.ID, name, typeLine, oracle, false)
	life := opp.Life
	effectstest.CastNoncreature(t, g)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch != nil {
		return ch, 0
	}
	effectstest.PassPriorityAroundTable(t, g)
	return nil, life - opp.Life
}

func TestQuestingBeastLeavesPingsUnasked(t *testing.T) {
	ch, lost := pingsBesideAnOpponents(t, "Questing Beast", "Legendary Creature — Beast", questingBeastOracleTrig96)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if lost != 3 {
		t.Errorf("the opponent lost %d, want 3 (Kessig's 1 and Guttersnipe's 2)", lost)
	}
}

func TestFrenziedBalothLeavesPingsUnasked(t *testing.T) {
	if ch, _ := pingsBesideAnOpponents(t, "Frenzied Baloth", "Creature — Beast", frenziedBalothOracleTrig96); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// Leyline of Punishment's "damage can't be prevented" covers the pings
// themselves: the board stays opaque.
func TestLeylineOfPunishmentStillAsks(t *testing.T) {
	before := promptsByReason(t, game.TriggerOrderReasonBoardOpaque)
	ch, _ := pingsBesideAnOpponents(t, "Leyline of Punishment", "Enchantment", leylinePunishmentOracleTrig96)
	if ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonBoardOpaque) - before; got != 1 {
		t.Errorf("counted %v under board_opaque, want 1", got)
	}
}
