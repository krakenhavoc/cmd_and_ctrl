package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_payment_test.go is Config.PriceExtraCombatPayments
// (extra_combat_payment.go, #8300): Hellkite Charger's {5}{R}{R} for an
// additional combat, asked in the bot's declare-attackers step.

// chargerPayment is the Charger's prompt with the Charger attacking seat 1
// (at life), seat 1's board given, and seven untapped lands, answered by p.
func chargerPayment(t *testing.T, p *heuristic.Policy, life int, theirs ...protocol.CardView) string {
	t.Helper()
	charger := creature(cardID(1), 0, "Hellkite Charger", 5, 5, keywords("flying", "haste"))
	charger.Tapped = true
	charger.AttackingTarget = seatID(1).String()
	charger.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "pay {5}{R}{R} for an additional combat",
		Purpose: &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: "attacked"}}}
	board := append(manaLands(7, 0, 100), charger)
	board = append(board, theirs...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life))},
		withTurn(9, 0, "declare_attackers"),
		withBattlefield(board...),
		withChoice(protocol.PendingChoiceView{
			ID: "charger", Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: charger.InstanceID, PayCost: "{5}{R}{R}",
			Reason: "Hellkite Charger — pay {5}{R}{R} to untap all attacking creatures and get an additional combat phase?",
		}),
	)
	yes, no := true, false
	in := input(0, v,
		choiceMove(t, 0, "charger", "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, "charger", "decline", map[string]any{"apply": no}),
	)
	return chose(t, in, decide(t, p, in))
}

func withoutExtraCombatPayments() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceExtraCombatPayments = false })
}

// A 0/10 with reach stops the Charger in the added combat too: the seven
// mana buy nothing, so the bot keeps them. Off, it pays, as before.
func TestChargerPaymentDeclinedWhenTheCombatAddsNothing(t *testing.T) {
	wall := creature(cardID(50), 1, "Wall of Reach", 0, 10, keywords("reach", "defender"))
	if got := chargerPayment(t, heuristic.New(), 30, wall); got != "decline" {
		t.Errorf("chose %q, want the payment declined: the added swing bounces off the wall", got)
	}
	if got := chargerPayment(t, withoutExtraCombatPayments(), 30, wall); got != "pay" {
		t.Errorf("PriceExtraCombatPayments off chose %q; the test no longer shows the difference", got)
	}
}

// An open seat at 10: the added swing is 5 more and, with the turn's own,
// the kill. The bot pays.
func TestChargerPaymentPaidWhenTheCombatHits(t *testing.T) {
	if got := chargerPayment(t, heuristic.New(), 10); got != "pay" {
		t.Errorf("chose %q, want the payment for the lethal second swing", got)
	}
}
