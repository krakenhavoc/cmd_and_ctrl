package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// card_tax_test.go is #6713's Config.TaxManaPerCard and ReadPromptLife:
// Mystic Remora's {4} for one card of an opponent's, and Ripples of
// Undeath's "pay {1} and 3 life" at 4 life.

// drawTax is an opponent's draw-unless tax of cost, from a source whose
// row declares one card for its controller, asked with no plan.
func drawTax(t *testing.T, p *heuristic.Policy, name, cost string) string {
	t.Helper()
	src := protocol.CardView{InstanceID: cardID(40), Name: name, Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Enchantment", ManaCost: "{U}",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw unless caster pays " + cost, Purpose: &protocol.PurposeView{Draws: 1}}}}
	lands := manaLands(5, 0, 100)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withTurn(9, 0, "precombat_main"),
		withBattlefield(append(lands, src)...),
		withChoice(protocol.PendingChoiceView{
			ID: "tax", Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: src.InstanceID, Reason: name + " — pay " + cost + "?", PayCost: cost,
		}),
	)
	yes, no := true, false
	in := input(0, v,
		choiceMove(t, 0, "tax", "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, "tax", "decline", map[string]any{"apply": no}),
	)
	return chose(t, in, decide(t, p, in))
}

func noCardTax() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.TaxManaPerCard = 0
	c.ReadPromptLife = false
	return heuristic.NewWithConfig(c)
}

// judged-aca8c89e-1875-s1, judged-ebe19919-1252-s0: Mystic Remora's {4}
// eats the bot's turn for one card of an opponent's. Rhystic Study's
// {1} is still paid.
func TestARemoraTaxIsDeclinedAndAStudyTaxPaid(t *testing.T) {
	if got := drawTax(t, heuristic.New(), "Mystic Remora", "{4}"); got != "decline" {
		t.Errorf("Mystic Remora's {4}: the heuristic chose %q, want decline", got)
	}
	if got := drawTax(t, heuristic.New(), "Rhystic Study", "{1}"); got != "pay" {
		t.Errorf("Rhystic Study's {1}: the heuristic chose %q, want pay", got)
	}
	if got := drawTax(t, noCardTax(), "Mystic Remora", "{4}"); got != "pay" {
		t.Errorf("with TaxManaPerCard off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// ripples is Ripples of Undeath's offer at life.
func ripples(t *testing.T, life int) aiseat.Input {
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)},
		withTurn(9, 0, "precombat_main"),
		withBattlefield(manaLands(3, 0, 100)...),
		withChoice(protocol.PendingChoiceView{
			ID: "ripples", Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: cardID(40), Reason: "Ripples of Undeath — pay {1} and 3 life to put one of the milled cards into your hand?", PayCost: "{1}",
		}),
	)
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, "ripples", "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, "ripples", "decline", map[string]any{"apply": no}),
	)
}

// judged-c9558cf3-1254-s3: at 4 life, 3 more for an unknown card is
// declined; at 30 it is paid.
func TestRipplesOfUndeathsLifeIsRead(t *testing.T) {
	if got := chose(t, ripples(t, 4), decide(t, heuristic.New(), ripples(t, 4))); got != "decline" {
		t.Errorf("at 4 life the heuristic chose %q, want decline", got)
	}
	if got := chose(t, ripples(t, 30), decide(t, heuristic.New(), ripples(t, 30))); got != "pay" {
		t.Errorf("at 30 life the heuristic chose %q, want pay", got)
	}
	if got := chose(t, ripples(t, 4), decide(t, noCardTax(), ripples(t, 4))); got != "pay" {
		t.Errorf("with ReadPromptLife off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
