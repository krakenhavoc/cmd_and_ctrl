package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_keeps_savers_test.go — #7538 (Config.AttackKeepsSavers): a
// creature whose {T} saves a creature stays home unless its damage is
// needed for a kill.

func saversAttack() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.AttackKeepsSavers = false
	return heuristic.NewWithConfig(cfg)
}

// saverTable is the bot's Mother of Runes (vigilant when asked) and a
// Bear already attacking seat 1, which is at `life` with no creatures.
func saverTable(t *testing.T, life int, vigilant bool) (protocol.GameView, []legal.Move) {
	mom := motherOfRunes(cardID(1))
	if vigilant {
		keywords("vigilance")(&mom)
	}
	bear := creature(cardID(2), 0, "Bear", 2, 2, tapped(), attacking(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life))},
		withBattlefield(mom, bear), withTurn(9, 0, "declare_attackers"))
	return v, []legal.Move{passMove(0), attackMove(t, 0, mom.InstanceID, 1)}
}

// The live table: an untapped Mother of Runes and no kill on offer. She
// stays home; with the switch off she swings for 1, as before #7538.
func TestMotherOfRunesStaysHomeWithoutAKill(t *testing.T) {
	v, moves := saverTable(t, 40, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("attacked with Mother of Runes, no kill on offer: %s", why)
	}
	if i, why := decideOn(t, saversAttack(), v, moves...); i != 1 {
		t.Errorf("switch off: chose %d (%s); want Mother of Runes to attack, as before #7538", i, why)
	}
}

// The alpha strike: the defender is at 3 and the Bear deals 2, so her
// point of damage is the kill, and she attacks. At 2 the Bear kills alone
// and she stays home.
func TestMotherOfRunesAttacksWhenTheKillNeedsHer(t *testing.T) {
	v, moves := saverTable(t, 3, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("defender at 3: chose %d (%s); want Mother of Runes in the lethal swing", i, why)
	}
	v, moves = saverTable(t, 2, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("defender at 2, dead to the Bear alone: attacked with Mother of Runes: %s", why)
	}
}

// Vigilance: attacking doesn't tap her (CR 702.20b), so she attacks as
// any creature does.
func TestAVigilantSaverAttacksAsUsual(t *testing.T) {
	v, moves := saverTable(t, 40, true)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("vigilant Mother of Runes: chose %d (%s); want her to attack", i, why)
	}
}

func TestAttackKeepsSaversIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().AttackKeepsSavers {
		t.Error("DefaultConfig: AttackKeepsSavers off")
	}
	if heuristic.BaselineConfig().AttackKeepsSavers {
		t.Error("BaselineConfig: AttackKeepsSavers on")
	}
}
