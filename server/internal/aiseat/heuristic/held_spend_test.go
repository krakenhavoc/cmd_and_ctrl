package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_spend_test.go is #7083's Config.HoldUpChargesRows and #7084's
// Config.InstantKeepsHeldMana (held_spend.go).

func freeRowSinks() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.HoldUpChargesRows = false })
}

func instantSpendsHeld() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.InstantKeepsHeldMana = false })
}

// rowSink is a Lion Sash whose exile row costs {2}{R}, as a Class level
// costs its row's mana: the move carries no stamped cost.
func rowSink(id string) protocol.CardView {
	c := lionSash(id)
	c.ActivatedAbilities[0].ManaCost = "{2}{R}"
	return c
}

// shieldSinkTable is 54001 A T13 cut down: the bot's own main phase at
// 6 life (Lion Sash halves the 6/6s' reach), two opposing 6/6s, Teferi's Protection in hand (the Riot
// Control of the game), three Mountains, and a {2}{R} mana sink whose
// move has no stamped cost.
func shieldSinkTable(t *testing.T, step string, active int, stamped bool) aiseat.Input {
	t.Helper()
	sink := rowSink(cardID(5))
	giants := []protocol.CardView{creature(cardID(1), 1, "Giant", 6, 6), creature(cardID(2), 1, "Giant", 6, 6)}
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(shield(cardID(20))), withLife(6)),
			newSeat(1, withHandCount(4), withGraveyard(creature(cardID(30), 1, "Opposing Titan", 6, 6))),
			newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(append(giants, sink), manaLands(3, 0, 100)...)...),
		withTurn(13, active, step),
	)
	var cost *legal.MoveCost
	if stamped {
		cost = &legal.MoveCost{Mana: "{2}{R}"}
	}
	return input(0, v, passMove(0),
		activateMove(t, 0, cardID(5), "Lion Sash: exile Opposing Titan", cost, cardTarget(cardID(30))),
		castMove(t, 0, cardID(20), "Cast Teferi's Protection"))
}

// 54001 A T13: the sink tapped the three lands held for the shield. With
// the row's cost charged, holdUp keeps them open.
func TestHoldUpChargesARowWithNoStampedCost(t *testing.T) {
	in := shieldSinkTable(t, "postcombat_main", 0, false)
	if got := chose(t, in, decide(t, freeRowSinks(), in)); got != "Lion Sash: exile Opposing Titan" {
		t.Fatalf("with HoldUpChargesRows off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold up: 3 mana for Teferi's Protection") {
		t.Errorf("chose %q (%q), want to hold up the shield's mana", got, d.Reason)
	}
}

// On an opponent's turn, the sink guard keeps the shield's mana too.
// #10413's keep for the active player's lethal attack (the two 6/6s at 6
// life) keeps it as well, so it is off for the difference.
func TestSinkKeepsAShieldsMana(t *testing.T) {
	in := shieldSinkTable(t, "begin_combat", 1, true)
	off := withConfig(func(c *heuristic.Config) { c.HoldUpChargesRows, c.AttackKeepsShield = false, false })
	if got := chose(t, in, decide(t, off, in)); got != "Lion Sash: exile Opposing Titan" {
		t.Fatalf("with HoldUpChargesRows off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to keep the shield's mana", got)
	}
}

// With a fourth land the sink leaves the shield's three: it is taken.
func TestSinkSpendsManaTheShieldDoesNotNeed(t *testing.T) {
	in := shieldSinkTable(t, "begin_combat", 1, true)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, manaLands(3, 0, 200)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Lion Sash: exile Opposing Titan" {
		t.Errorf("chose %q, want the sink: six lands pay both", got)
	}
}

// heldTerminateTable is 54406 A cut down: an opponent's turn, Terminate
// held for an opposing creature not in combat, an opposing artifact a
// {1}{R} instant can destroy, and one Mountain beside Swamps.
func heldTerminateTable(t *testing.T, swamps int) aiseat.Input {
	t.Helper()
	yedora := creature(cardID(2), 1, "Yedora", 5, 5)
	bident := protocol.CardView{InstanceID: cardID(3), Name: "Bident of Thassa", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Legendary Enchantment Artifact", ManaCost: "{2}{U}{U}"}
	term := spell(cardID(20), 0, "Terminate", "{B}{R}")
	term.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	abrade := spell(cardID(21), 0, "Abrade", "{1}{R}")
	abrade.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	bf := []protocol.CardView{yedora, bident,
		manaLand(cardID(100), 0, "Mountain", "Basic Land — Mountain", "{R}"),
	}
	for i := 0; i < swamps; i++ {
		bf = append(bf, manaLand(cardID(110+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(term, abrade), withLife(20)),
		newSeat(1, withHandCount(4)),
		newSeat(2, withHandCount(4)),
	}, withBattlefield(bf...), withTurn(9, 1, "upkeep"))
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Terminate Yedora", cardTarget(yedora.InstanceID)),
		castMove(t, 0, cardID(21), "Abrade Bident", cardTarget(bident.InstanceID)),
	)
}

// 54406 A: Abrade at Bident tapped the only red source held for
// Terminate. Now it waits.
func TestInstantKeepsAHeldRemovalsColour(t *testing.T) {
	in := heldTerminateTable(t, 3)
	if got := chose(t, in, decide(t, instantSpendsHeld(), in)); got != "Abrade Bident" {
		t.Fatalf("with InstantKeepsHeldMana off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want to keep Terminate's red source", got, d.Reason)
	}
}

// heldGraspTax is the Tithe's "pay {2}?" in the same window as
// heldGraspSink, with the opponent's Smothering Tithe declaring its
// Treasure. extra adds Swamps.
func heldGraspTax(t *testing.T, extra int) aiseat.Input {
	t.Helper()
	in := heldGraspSink(t, "begin_combat", extra)
	v := in.View
	tithe := protocol.CardView{InstanceID: cardID(40), Name: "Smothering Tithe", Owner: seatID(2).String(), Controller: seatID(2).String(),
		TypeLine: "Enchantment", ManaCost: "{3}{W}",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Treasure unless that player pays {2}", Purpose: &protocol.PurposeView{Tokens: 1}}}}
	v.Battlefield.Cards = append(v.Battlefield.Cards, tithe)
	v.PendingChoices = []protocol.PendingChoiceView{{
		ID: "choice-tithe", Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Source: cardID(40), Reason: "Smothering Tithe — pay {2}?", PayCost: "{2}",
	}}
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, "choice-tithe", "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, "choice-tithe", "decline", map[string]any{"apply": no}),
	)
}

// heldThenTax plays the hold window and then the tax window on one
// policy, as a seat does.
func heldThenTax(t *testing.T, p *heuristic.Policy, extra int) (aiseat.Decision, aiseat.Input) {
	t.Helper()
	hold := heldGraspSink(t, "begin_combat", extra)
	if got := chose(t, hold, decide(t, p, hold)); got != "Pass priority" && extra == 0 {
		t.Fatalf("the hold window chose %q, want to hold Infernal Grasp", got)
	}
	in := heldGraspTax(t, extra)
	return decide(t, p, in), in
}

// 55302 A: the Tithe's {2} was paid with Infernal Grasp held and exactly
// two lands. Now the bot declines.
func TestTaxDeclinedForAHeldRemoval(t *testing.T) {
	if d, in := heldThenTax(t, instantSpendsHeld(), 0); chose(t, in, d) != "pay" {
		t.Fatalf("with InstantKeepsHeldMana off chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
	d, in := heldThenTax(t, heuristic.New(), 0)
	if got := chose(t, in, d); got != "decline" || !strings.Contains(d.Reason, "Infernal Grasp") {
		t.Errorf("chose %q (%s), want to decline and keep Infernal Grasp's mana", got, d.Reason)
	}
}

// With two more Swamps the tax leaves the Grasp payable: it is paid.
func TestTaxPaidWhenTheHeldCardStaysPayable(t *testing.T) {
	if d, in := heldThenTax(t, heuristic.New(), 2); chose(t, in, d) != "pay" {
		t.Errorf("chose %q (%s), want to pay: two Swamps still cast the Grasp", chose(t, in, d), d.Reason)
	}
}
