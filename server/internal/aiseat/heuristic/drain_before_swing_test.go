package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_before_swing_test.go is #6724's Config.DrainBeforeSwing
// (death_drain.go, fodderDrainKill).

func swingBeforeDrain() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DrainBeforeSwing = false })
}

// soultraderTable is judged-b915aa92-1464-s1 cut down: the bot's first
// main phase with Warren Soultrader (pay 1 life, sacrifice another
// creature), Syr Konrad (1 to each opponent when another creature
// dies, the commander), Falkenrath Noble (drain 1, sick) and three
// fodder creatures, against a seat at life with no creatures. The
// all-in swing kills that seat too, so the drain alone kills no more.
func soultraderTable(t *testing.T, life, myLife int) (protocol.GameView, []legal.Move) {
	t.Helper()
	trader := feeder(cardID(3), 0)
	trader.Name = "Warren Soultrader"
	trader.ActivatedAbilities[0].LifeCost = 1
	konrad := drainer(cardID(1), 0, "Syr Konrad, the Grim", 0, 0)
	konrad.Power, konrad.Toughness, konrad.IsCommander = 5, 4, true
	konrad.AbilityRows[0].Purpose = &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true,
		DeathPayoffOthersOnly: true, DamageEachOpponent: 1}
	noble := drainer(cardID(2), 0, "Falkenrath Noble", 0, 1, sick())
	wurm := creature(cardID(5), 0, "Phyrexian Wurm", 3, 3)
	wurm.IsToken = true
	belcher := creature(cardID(6), 0, "Plague Belcher", 3, 2)
	hart := creature(cardID(7), 0, "Burnished Hart", 2, 2)
	board := append(swamps(2, 40), trader, konrad, noble, wurm, belcher, hart)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(myLife)), newSeat(1, withLife(life)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		sacMove(t, 0, cardID(3), "Soultrader: sacrifice Phyrexian Wurm", cardID(5)),
		sacMove(t, 0, cardID(3), "Soultrader: sacrifice Syr Konrad", cardID(1)),
		sacMove(t, 0, cardID(3), "Soultrader: sacrifice Plague Belcher", cardID(6)),
		sacMove(t, 0, cardID(3), "Soultrader: sacrifice Burnished Hart", cardID(7)),
		sacMove(t, 0, cardID(3), "Soultrader: sacrifice Falkenrath Noble", cardID(2)),
	}
	return v, moves
}

// At 6: three fodder deaths drain 3 from Konrad and 3 from the Noble.
// The bot sacrifices fodder before combat, never Konrad or the Noble.
func TestFodderDrainKillsBeforeTheSwing(t *testing.T) {
	v, moves := soultraderTable(t, 6, 24)
	if i, why := decideOn(t, swingBeforeDrain(), v, moves...); strings.Contains(why, "drain kill") {
		t.Fatalf("with DrainBeforeSwing off chose %q (%s); the test no longer shows the difference", moves[i].Label, why)
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 && i != 3 && i != 4 {
		t.Fatalf("chose %q (%s), want a fodder creature sacrificed for the drain", moves[i].Label, why)
	}
	if !strings.Contains(why, "drain kill") {
		t.Errorf("reason %q does not name the drain kill", why)
	}
}

// At 7 the fodder drains only 6: no sacrifice.
func TestNoFodderDrainShortOfTheKill(t *testing.T) {
	v, moves := soultraderTable(t, 7, 24)
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("at 7 chose %q (%s), want no drain sacrifice", moves[i].Label, why)
	}
}

// At 3 life the three activations' life would kill the bot: no drain.
func TestNoFodderDrainThatPaysTheBotsLife(t *testing.T) {
	v, moves := soultraderTable(t, 6, 3)
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("at 3 life chose %q (%s), want no drain sacrifice", moves[i].Label, why)
	}
}
