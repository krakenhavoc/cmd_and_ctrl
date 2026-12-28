package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_one_target_test.go is Config.PriceOneTargetUntaps (#8300):
// Seize the Day's "Untap target creature. After this main phase, there is
// an additional combat phase followed by an additional main phase." The
// added combat's attackers are the creatures still untapped plus the one
// it untaps.

func noOneTargetUntaps() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceOneTargetUntaps = false
	return heuristic.NewWithConfig(cfg)
}

// seizeTable is the bot's main phase in step: a 6/6 and two 2/2s (tapped
// and logged as attackers this turn when attacked is set), five
// Mountains, an opponent on oppLife with no creatures, and in hand Seize
// the Day and a vanilla 4/4 for the same {3}{R}. The moves are pass, Seize
// the Day at the 6/6, Seize the Day at a 2/2 and the 4/4.
func seizeTable(t *testing.T, step string, oppLife int, attacked bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	bf := manaLands(5, 0, 90)
	var log []protocol.LogEvent
	sizes := []int{6, 2, 2}
	for i, s := range sizes {
		c := creature(cardID(10+i), 0, "Bear", s, s)
		if attacked {
			c.Tapped = true
			log = append(log, protocol.LogEvent{Kind: protocol.LogAttack, Turn: 6, CardID: c.InstanceID})
		}
		bf = append(bf, c)
	}
	spell := sorcery(cardID(1), 0, "Seize the Day", "{3}{R}", &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: "one_target"})
	body := creature(cardID(2), 0, "Hill Giant", 4, 4)
	body.ManaCost = "{3}{R}"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(spell, body)), newSeat(1, withLife(oppLife))},
		withBattlefield(bf...), withTurn(6, 0, step))
	v.Log = log
	return v, []legal.Move{
		passMove(0),
		castMove(t, 0, cardID(1), "Cast Seize the Day", cardTarget(cardID(10))),
		castMove(t, 0, cardID(1), "Cast Seize the Day", cardTarget(cardID(11))),
		castMove(t, 0, cardID(2), "Cast Hill Giant"),
	}
}

// After the team attacked, Seize the Day untaps the 6/6 for 6 more at a
// seat on 6: it goes at the 6/6, over the 4/4 the flat proxy picks.
func TestSeizeTheDayUntapsTheBiggestAttackerForTheKill(t *testing.T) {
	v, moves := seizeTable(t, "postcombat_main", 6, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the 6/6 untapped kills the seat on 6", i, why)
	}
	if i, _ := decideOn(t, noOneTargetUntaps(), v, moves...); i == 1 {
		t.Errorf("with the switch off Seize the Day went at the 6/6 too; the test no longer shows the difference")
	}
}

// Before combat the added combat only comes first: what attacks in it is
// tapped for the turn's own, and the one untap has nothing to untap. It
// waits for the postcombat main.
func TestSeizeTheDayWaitsBeforeCombat(t *testing.T) {
	v, moves := seizeTable(t, "precombat_main", 6, false)
	moves = moves[:3]
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("decided %d (%s); before combat it adds no attack, so it waits", i, why)
	}
}

// Guard: the declaration is read only under the switch, so the other
// shapes keep their prices (Overpowering Attack after combat still goes).
func TestOneTargetSwitchLeavesTheOtherShapes(t *testing.T) {
	v, moves := extraCombatTable(t, "postcombat_main", 12, true, "attacked")
	if i, why := decideOn(t, noOneTargetUntaps(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); Overpowering Attack's price does not depend on the switch", i, why)
	}
}

func TestPriceOneTargetUntapsIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceOneTargetUntaps || heuristic.BaselineConfig().PriceOneTargetUntaps {
		t.Fatal("PriceOneTargetUntaps wants on in DefaultConfig and off in BaselineConfig")
	}
}
