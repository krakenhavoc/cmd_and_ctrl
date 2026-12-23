package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_sweep_test.go pins Config.AttackCountsOwnSweep (#7499) on
// judged-eb7fca4d-1025-s3's choice, cut to the two seats: a 2/1 whose
// attack trigger deals 1 damage to each creature without flying the
// defending player controls.

func salamander(id string) protocol.CardView {
	c := creature(id, 0, "Scalding Salamander", 2, 1)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
		Fires: "self_attacks",
		Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 1, OpponentsOnly: true, Partial: true, DefendingPlayer: true, SparesKeyword: "flying"},
	}}}
	return c
}

// sweepAttack is the seat the bot sends its one attacker at, "" for none.
// Seat 1 has weak, seat 2 a 3/2 flier.
func sweepAttack(t *testing.T, on bool, atk protocol.CardView, weak ...protocol.CardView) string {
	t.Helper()
	cards := append([]protocol.CardView{atk, creature(cardID(900), 2, "Nightshade Schemers", 3, 2, keywords("flying"))}, weak...)
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withLife(34)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(cards...), withTurn(10, 0, "declare_attackers")),
		passMove(0), attackMove(t, 0, atk.InstanceID, 1), attackMove(t, 0, atk.InstanceID, 2))
	cfg := heuristic.DefaultConfig()
	cfg.AttackCountsOwnSweep = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: move %d, %s", on, d.Index, d.Reason)
	switch d.Index {
	case 1:
		return "weak"
	case 2:
		return "flier"
	}
	return ""
}

func TestAnAttackCountsTheCreaturesItsTriggerKills(t *testing.T) {
	rat, eel := creature(cardID(901), 1, "Rank Rat", 1, 1), creature(cardID(902), 1, "Coral Eel", 2, 1)
	if got := sweepAttack(t, true, salamander(cardID(1)), rat, eel); got != "weak" {
		t.Errorf("attacked %q, want the seat whose creatures the trigger kills", got)
	}
	if got := sweepAttack(t, false, salamander(cardID(1)), rat, eel); got == "weak" {
		t.Error("switch off: attacked the same seat; the test no longer shows the difference")
	}
	// Creatures the trigger does not kill still block.
	for _, b := range []protocol.CardView{
		creature(cardID(901), 1, "Bear", 2, 2),
		creature(cardID(901), 1, "Bird", 2, 1, keywords("flying")),
		creature(cardID(901), 1, "Idol", 2, 1, keywords("indestructible")),
	} {
		if got := sweepAttack(t, true, salamander(cardID(1)), b); got == "weak" {
			t.Errorf("attacked into the untapped %s, which the trigger does not kill", b.Name)
		}
	}
}
