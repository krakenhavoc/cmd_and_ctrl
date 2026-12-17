package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_tokens_test.go pins #6723's Config.AttackTokensInKill
// (attack_tokens.go): Adeline's attacking Human counts in the all-in.

// judged-4e55b92c-1691-s1 at a readable size: seat 1 is on 5 with two
// 2/2 blockers, and the bot has Adeline (5/4) and three 2/2 Cats. The
// blockers stop Adeline and a Cat, so 4 gets through; the Human her
// trigger makes attacking seat 1 is the fifth point.
func TestAdelinesHumanCountsTowardTheKill(t *testing.T) {
	adeline := creature(cardID(10), 0, "Adeline", 5, 4, commander(), keywords("vigilance"))
	adeline.AbilityRows = []protocol.AbilityRowView{{
		Kind:  "triggered",
		Label: "A tapped and attacking Human for each opponent",
		Purpose: &protocol.PurposeView{
			Fires: "you_attack", Tokens: 1, CreatureTokens: 1, PerOpponent: true,
		},
	}}
	cards := []protocol.CardView{
		adeline,
		creature(cardID(20), 1, "Bear", 2, 2),
		creature(cardID(21), 1, "Bear", 2, 2),
	}
	moves := []legal.Move{passMove(0), attackMove(t, 0, cardID(10), 1)}
	for i := 11; i < 14; i++ {
		cards = append(cards, creature(cardID(i), 0, "Cat", 2, 2))
		moves = append(moves, attackMove(t, 0, cardID(i), 1))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(5)), newSeat(2, withLife(0), withEliminated()), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(cards...),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, moves...)
	on := decide(t, pushPolicy(func(*heuristic.Config) {}), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat1 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want the all-in at seat 1", got, on.Reason)
	}
	off := decide(t, pushPolicy(func(c *heuristic.Config) { c.AttackTokensInKill = false }), in)
	if strings.Contains(off.Reason, "all-in for the kill") {
		t.Fatalf("knob off: %s; want no all-in, 4 through against 5 life", off.Reason)
	}
}
