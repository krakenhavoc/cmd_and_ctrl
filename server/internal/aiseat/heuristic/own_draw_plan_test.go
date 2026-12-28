package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_draw_plan_test.go is Config.OwnDrawKeepsMana (#9579): the bot's
// own "you may pay {1}. If you do, draw a card" (Mentor of the Meek)
// asked between two of its plan's casts. The board is tax_test.go's: the
// plan casts Arcane Signet, then Ornithopter of Paradise on the Signet's
// mana, and the Mentor asks for {1} while the Signet is on the stack.

const mentorChoice = "choice-mentor"

func ownMentor() protocol.CardView {
	m := creature(cardID(41), 0, "Mentor of the Meek", 2, 2)
	m.ManaCost = "{2}{W}"
	m.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "may pay {1} to draw", Purpose: &protocol.PurposeView{Draws: 1}}}
	return m
}

func mentorPlanWindow(t *testing.T, extra int) aiseat.Input {
	lands := taxLands(1 + extra)
	for i := range lands {
		lands[i].Tapped = false
	}
	v := newView(taxSeats(taxSignet(), taxDork(), taxBig()),
		withTurn(3, 0, "precombat_main"),
		withBattlefield(append(lands, ownMentor())...),
	)
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(11), "Cast Ornithopter of Paradise", "{2}"),
		stampedCast(t, cardID(10), "Cast Arcane Signet", "{2}"),
	)
}

func mentorWindow(t *testing.T, extra int) aiseat.Input {
	signet := taxSignet()
	v := newView(taxSeats(taxDork(), taxBig()),
		withTurn(3, 0, "precombat_main"),
		withBattlefield(append(taxLands(1+extra), ownMentor())...),
		withStack(signet),
		withChoice(protocol.PendingChoiceView{
			ID: mentorChoice, Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: cardID(41), Reason: "Mentor of the Meek — pay {1} to draw a card?", PayCost: "{1}", AcceptDraws: 1,
		}),
	)
	v.StackItems = []protocol.StackItemView{{ID: "item-signet", Kind: "spell", Controller: seatID(0).String(), Owner: seatID(0).String(), SourceCardID: signet.InstanceID}}
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, mentorChoice, "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, mentorChoice, "decline", map[string]any{"apply": no}),
	)
}

func planThenMentor(t *testing.T, cfg heuristic.Config, extra int) (aiseat.Decision, aiseat.Input) {
	t.Helper()
	p := heuristic.NewWithConfig(cfg)
	pin := mentorPlanWindow(t, extra)
	if got := chose(t, pin, decide(t, p, pin)); got != "Cast Arcane Signet" {
		t.Fatalf("the plan window casts %q, want Arcane Signet", got)
	}
	in := mentorWindow(t, extra)
	return decide(t, p, in), in
}

func TestOwnMayPayDrawIsDeclinedWhenItWouldStrandThePlan(t *testing.T) {
	d, in := planThenMentor(t, heuristic.DefaultConfig(), 0)
	if got := chose(t, in, d); got != "decline" {
		t.Errorf("the bot chose %q (%s), want to decline: paying leaves one mana for the {2} Ornithopter", got, d.Reason)
	}
	if !strings.Contains(d.Reason, "Ornithopter of Paradise") {
		t.Errorf("reason %q does not name the plan member", d.Reason)
	}

	off := heuristic.DefaultConfig()
	off.OwnDrawKeepsMana = false
	if d, in := planThenMentor(t, off, 0); chose(t, in, d) != "pay" {
		t.Errorf("with OwnDrawKeepsMana off the bot chose %q, want to pay as before", chose(t, in, d))
	}
}

func TestOwnMayPayDrawIsPaidWhenThePlanStaysPayable(t *testing.T) {
	if d, in := planThenMentor(t, heuristic.DefaultConfig(), 1); chose(t, in, d) != "pay" {
		t.Errorf("the bot chose %q (%s), want to pay: the plan stays payable", chose(t, in, d), d.Reason)
	}
	in := mentorWindow(t, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "pay" {
		t.Errorf("with no plan the bot chose %q, want to pay", got)
	}
}

// heldMindsEye is held_spend_test.go's hold board with the bot's own
// Mind's Eye asking "pay {1} to draw a card?" as an opponent draws.
// extra adds Swamps.
func heldMindsEye(t *testing.T, extra int) aiseat.Input {
	t.Helper()
	in := heldGraspSink(t, "begin_combat", extra)
	v := in.View
	eye := protocol.CardView{InstanceID: cardID(42), Name: "Mind's Eye", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{5}",
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "may pay {1} to draw", Purpose: &protocol.PurposeView{Draws: 1}}}}
	v.Battlefield.Cards = append(v.Battlefield.Cards, eye)
	v.PendingChoices = []protocol.PendingChoiceView{{
		ID: "choice-eye", Kind: "pay_unless", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Source: cardID(42), Reason: "Mind's Eye — pay {1} to draw a card?", PayCost: "{1}", AcceptDraws: 1,
	}}
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, "choice-eye", "pay", map[string]any{"apply": yes}),
		choiceMove(t, 0, "choice-eye", "decline", map[string]any{"apply": no}),
	)
}

func heldThenMindsEye(t *testing.T, p *heuristic.Policy, extra int) (aiseat.Decision, aiseat.Input) {
	t.Helper()
	hold := heldGraspSink(t, "begin_combat", extra)
	if got := chose(t, hold, decide(t, p, hold)); got != "Pass priority" && extra == 0 {
		t.Fatalf("the hold window chose %q, want to hold Infernal Grasp", got)
	}
	in := heldMindsEye(t, extra)
	return decide(t, p, in), in
}

func TestOwnMayPayDrawIsDeclinedForAHeldRemoval(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.OwnDrawKeepsMana = false })
	if d, in := heldThenMindsEye(t, off, 0); chose(t, in, d) != "pay" {
		t.Fatalf("with OwnDrawKeepsMana off chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
	d, in := heldThenMindsEye(t, heuristic.New(), 0)
	if got := chose(t, in, d); got != "decline" || !strings.Contains(d.Reason, "Infernal Grasp") {
		t.Errorf("chose %q (%s), want to decline and keep Infernal Grasp's mana", got, d.Reason)
	}
	if d, in := heldThenMindsEye(t, heuristic.New(), 2); chose(t, in, d) != "pay" {
		t.Errorf("with two more Swamps chose %q (%s), want to pay: the Grasp stays castable", chose(t, in, d), d.Reason)
	}
}
