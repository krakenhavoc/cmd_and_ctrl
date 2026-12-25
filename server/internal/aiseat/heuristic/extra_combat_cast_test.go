package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_cast_test.go is Config.PriceExtraCombatCasts (#8287).

func noExtraCombatCasts() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceExtraCombatCasts = false
	return heuristic.NewWithConfig(cfg)
}

// extraCombatTable is the bot's main phase in step: three 4/4s (tapped
// and logged as attackers this turn when attacked is set), five
// Mountains, an opponent on oppLife with no creatures, and in hand the
// extra-combat sorcery and a vanilla 4/4 for the same {3}{R}.
func extraCombatTable(t *testing.T, step string, oppLife int, attacked bool, who string) (protocol.GameView, []legal.Move) {
	t.Helper()
	bf := manaLands(5, 0, 90)
	var log []protocol.LogEvent
	for i := 0; i < 3; i++ {
		c := creature(cardID(10+i), 0, "Bear", 4, 4)
		if attacked {
			c.Tapped = true
			log = append(log, protocol.LogEvent{Kind: protocol.LogAttack, Turn: 6, CardID: c.InstanceID})
		}
		bf = append(bf, c)
	}
	spell := sorcery(cardID(1), 0, "Extra Combat", "{3}{R}", &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: who})
	body := creature(cardID(2), 0, "Hill Giant", 4, 4)
	body.ManaCost = "{3}{R}"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(spell, body)), newSeat(1, withLife(oppLife))},
		withBattlefield(bf...), withTurn(6, 0, step))
	v.Log = log
	return v, []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Extra Combat"), castMove(t, 0, cardID(2), "Cast Hill Giant")}
}

// Resurgence before combat: three vigilant 4/4s swing twice, 24 at a
// seat on 24. The spell is cast over the 4/4; without the switch it sat
// at the floor (+1.20) under the 4/4 (+4.02).
func TestVigilantExtraCombatIsCastForTheKillBeforeCombat(t *testing.T) {
	v, moves := extraCombatTable(t, "precombat_main", 24, false, "vigilant")
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the second vigilant swing kills, so the spell goes", i, why)
	}
	if i, _ := decideOn(t, noExtraCombatCasts(), v, moves...); i == 1 {
		t.Errorf("with the switch off the spell was cast too; the test no longer shows the difference")
	}
	// One swing already kills a seat on 10: the spell adds no kill.
	v, moves = extraCombatTable(t, "precombat_main", 10, false, "vigilant")
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("at 10 life decided %d (%s); the turn's own swing kills, so the spell is not the play", i, why)
	}
}

// Overpowering Attack before combat untaps nothing: it waits.
func TestAttackersExtraCombatWaitsForCombat(t *testing.T) {
	v, moves := extraCombatTable(t, "precombat_main", 24, false, "attacked")
	moves = moves[:2]
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("decided %d (%s); before combat it untaps nobody, so it waits", i, why)
	}
	if i, _ := decideOn(t, noExtraCombatCasts(), v, moves...); i != 1 {
		t.Errorf("with the switch off the floor no longer casts it before combat; the test no longer shows the difference")
	}
}

// After the three 4/4s attacked, Overpowering Attack untaps them for 12
// more at a seat on 12.
func TestAttackersExtraCombatIsCastForTheKillAfterCombat(t *testing.T) {
	v, moves := extraCombatTable(t, "postcombat_main", 12, true, "attacked")
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the untapped attackers kill, so the spell goes", i, why)
	}
	if i, _ := decideOn(t, noExtraCombatCasts(), v, moves...); i == 1 {
		t.Errorf("with the switch off the spell was cast too; the test no longer shows the difference")
	}
	// Nothing attacked: nothing to untap.
	v, moves = extraCombatTable(t, "postcombat_main", 12, false, "attacked")
	v.Log = nil
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("decided %d (%s); nothing attacked, so the spell untaps nobody", i, why)
	}
}

func TestPriceExtraCombatCastsIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceExtraCombatCasts || heuristic.BaselineConfig().PriceExtraCombatCasts {
		t.Fatal("PriceExtraCombatCasts wants on in DefaultConfig and off in BaselineConfig")
	}
}
