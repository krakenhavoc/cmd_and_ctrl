package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_menace_test.go pins Config.AttackReadsMenace (#7630): an attack
// by a creature with menace is not priced as blocked by a lone creature.

func menaceOff(c *heuristic.Config) { c.AttackReadsMenace = false }

// menaceTable is judged-09e6db9b-1754-s3 cut down: the bot's 3/3, and an
// 8/8 at every other seat, with `extra` beside them.
func menaceTable(t *testing.T, kws []string, extra ...protocol.CardView) protocol.GameView {
	t.Helper()
	cards := append([]protocol.CardView{
		creature(cardID(1), 0, "Rampaging Ferocidon", 3, 3, keywords(kws...)),
		creature(cardID(10), 1, "Hydra", 8, 8),
		creature(cardID(20), 2, "Hydra", 8, 8),
		creature(cardID(30), 3, "Hydra", 8, 8),
	}, extra...)
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 0, "declare_attackers"))
}

func TestAMenaceAttackerGoesPastALoneBlocker(t *testing.T) {
	// Seats 1 and 2 can double-block; seat 3 has the 8/8 alone.
	v := menaceTable(t, []string{"menace"},
		creature(cardID(11), 1, "Bear", 2, 2), creature(cardID(21), 2, "Bear", 2, 2))
	in := input(0, v, everySeatAttack(t, cardID(1))...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat3 ") {
		t.Fatalf("decided %q (%s); want the attack at the seat with one blocker", got, d.Reason)
	}
	if off := decideWith(t, in, menaceOff); off.Index != 0 {
		t.Fatalf("switch off: decided %q (%s); the test no longer shows the difference", chose(t, in, off), off.Reason)
	}
}

// Two creatures at every seat can block it together, and without menace
// one is enough: the attacker stays home in both.
func TestABlockableAttackerStillStaysHome(t *testing.T) {
	for name, v := range map[string]protocol.GameView{
		"menace into two blockers": menaceTable(t, []string{"menace"},
			creature(cardID(11), 1, "Bear", 2, 2), creature(cardID(21), 2, "Bear", 2, 2), creature(cardID(31), 3, "Bear", 2, 2)),
		"no menace into one": menaceTable(t, nil),
	} {
		in := input(0, v, everySeatAttack(t, cardID(1))...)
		if d := decideWith(t, in, nil); d.Index != 0 {
			t.Errorf("%s: decided %q (%s); want a pass", name, chose(t, in, d), d.Reason)
		}
	}
}

func TestAttackReadsMenaceIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().AttackReadsMenace {
		t.Error("DefaultConfig: AttackReadsMenace off")
	}
	if heuristic.BaselineConfig().AttackReadsMenace {
		t.Error("BaselineConfig: AttackReadsMenace on")
	}
}
