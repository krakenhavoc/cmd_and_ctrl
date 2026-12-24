package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_combat_test.go pins Config.CrackBackCombatCounters (#7692,
// crack_back_combat.go).

// combatRowBoard is the bot on 12 with one Bear, seat 1 open, and seat 2
// with a tapped 2/2, a tapped 2/2 Wurm whose triggered row declares pp,
// and an enchantment declaring doubler.
func combatRowBoard(t *testing.T, pp, doubler *protocol.PurposeView) aiseat.Input {
	wurm := creature(cardID(901), 2, "Wurm", 2, 2, tapped())
	wurm.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Put counters on each creature you control", Purpose: pp}}
	season := land(cardID(800), 2)
	season.Name, season.TypeLine, season.Purpose = "Season", "Enchantment", doubler
	v := newView([]protocol.PlayerView{newSeat(0, withLife(12)), newSeat(1), newSeat(2)},
		withBattlefield(creature(cardID(1), 0, "Bear", 2, 2), creature(cardID(900), 2, "Ogre", 2, 2, tapped()), wurm, season),
		withTurn(21, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
}

// Ouroboroid's row under a doubler makes two 2/2s two 6/6s: 12 at 12 life
// with nothing home, 6 with the Bear in front of one. Read at 4 power
// together, the Bear left.
func TestBlockerStaysHomeAgainstCombatCounters(t *testing.T) {
	in := combatRowBoard(t, &protocol.PurposeView{Fires: "your_combat", TeamCountersSourcePower: true}, &protocol.PurposeView{DoublesPlusOneCounters: true})
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Pass") {
		t.Fatalf("decided %q (%s); seat 2 swings for 12 after its counters, so the Bear stays home", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackBackCombatCounters = false })
	if got := chose(t, in, off); !strings.Contains(got, "Attack") {
		t.Fatalf("switch off: decided %q (%s); want the old attack", got, off.Reason)
	}
}

// Counters on a row that does not fire at the beginning of combat, or on
// creatures the seat doesn't have, change nothing.
func TestCombatCountersNeedACombatRowThatReaches(t *testing.T) {
	doubler := &protocol.PurposeView{DoublesPlusOneCounters: true}
	for name, pp := range map[string]*protocol.PurposeView{
		"undeclared":      nil,
		"a cast trigger":  {Fires: "you_cast", TeamCounters: 4},
		"another subtype": {Fires: "your_combat", TeamCounters: 4, TeamSubtype: "Merfolk"},
	} {
		in := combatRowBoard(t, pp, doubler)
		d := decideWith(t, in, nil)
		if got := chose(t, in, d); !strings.Contains(got, "Attack") {
			t.Errorf("%s: decided %q (%s); 4 power at 12 life lets the Bear attack", name, got, d.Reason)
		}
	}
}
