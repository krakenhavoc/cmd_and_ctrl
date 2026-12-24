package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_shield_test.go is #7629's Config.CounterOpposingShields, from
// judged-8f8ac39a-1745-s0: an opponent protects a pick of the bot's own spell.

// counterShieldInput is a protection spell at an opponent's creature, with
// the bot's own spell on the stack aimed at pick, and a counter in hand.
func counterShieldInput(t *testing.T, kw, pick string) aiseat.Input {
	t.Helper()
	negate := spell(cardID(30), 0, "Negate", "{1}{U}")
	negate.TargetMode = "stack_spell"
	negate.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(negate)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{creature(cardID(1), 1, "Altisaur", 6, 6), creature(cardID(2), 2, "Bear", 3, 3)},
			manaLands(3, 0, 100)...)...),
		withTurn(9, 1, "precombat_main"))
	pendingSpell(&v, spell(cardID(40), 0, "Mystic Confluence", "{3}{U}{U}"), pick)
	pendingSpell(&v, shieldSpell(cardID(41), 1, kw), cardID(1))
	return input(0, v, passMove(0), castMove(t, 0, cardID(30), "Negate the shield", cardTarget(cardID(41))))
}

func TestCounterStopsTheShieldOnOurPick(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.CounterOpposingShields = false
	in := counterShieldInput(t, "protection", cardID(1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Negate the shield" {
		t.Errorf("chose %q, want the counter that keeps our spell working", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
		t.Errorf("with the switch off chose %q; the test no longer shows the difference", got)
	}
	// A shield on something our spell does not aim at is not worth a counter,
	// nor is one that does not stop the spell.
	for _, in := range []aiseat.Input{counterShieldInput(t, "protection", cardID(2)), counterShieldInput(t, "flying", cardID(1))} {
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
			t.Errorf("chose %q, want the counter kept", got)
		}
	}
}
