package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_up_plan_test.go is #10088 on tax_test.go's board: the plan casts
// Arcane Signet, then Ornithopter of Paradise on the Signet's mana and the
// Island kept for it. With the Signet on the stack a face-down creature of
// the bot's may be turned up for {1}.

const flipLabel = "Turn face up {1} (morph) Temur War Shaman"

func faceDownShaman() protocol.CardView {
	m := creature(cardID(60), 0, "Morph", 2, 2)
	m.TypeLine = "Creature"
	m.FaceDown, m.FaceVisible = true, true
	m.FaceUp = &protocol.FaceUpView{Name: "Temur War Shaman", TypeLine: "Creature — Human Shaman", Power: 4, Toughness: 5}
	// What it does when it turns up, so the flip clears the bar.
	m.Purpose = &protocol.PurposeView{TurnedFaceUp: &protocol.PurposeView{Draws: 2}}
	m.SpecialActions = []protocol.SpecialActionView{{Kind: "turn_face_up", Label: flipLabel, Cost: "{1}", Available: true, Route: "morph"}}
	return m
}

func flipMove(id string) legal.Move {
	raw := []byte(`{"card_id":"` + id + `","kind":"turn_face_up","route":"morph"}`)
	return legal.Move{Type: legal.TypeSpecialAction, Player: seatID(0), Kind: legal.KindSpecialAction,
		Label: flipLabel, Source: uuid.MustParse(id), Params: raw}
}

// flipWindow is the Signet on the stack, with `extra` more Forests
// untapped, and the flip on offer.
func flipWindow(t *testing.T, extra int) aiseat.Input {
	t.Helper()
	signet := taxSignet()
	v := newView(taxSeats(taxDork(), taxBig()),
		withTurn(3, 0, "precombat_main"),
		withBattlefield(append(taxLands(1+extra), faceDownShaman())...),
		withStack(signet),
	)
	v.StackItems = []protocol.StackItemView{{ID: "item-signet", Kind: "spell", Controller: seatID(0).String(), Owner: seatID(0).String(), SourceCardID: signet.InstanceID}}
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), flipMove(cardID(60)))
}

// planThenFlip plays the plan window, with the face-down creature beside
// it, and then the flip window on one policy, as a seat does.
func planThenFlip(t *testing.T, cfg heuristic.Config, extra int) (aiseat.Decision, aiseat.Input) {
	t.Helper()
	p := heuristic.NewWithConfig(cfg)
	pin := planWindow(t, extra)
	pin.View.Battlefield.Cards = append(pin.View.Battlefield.Cards, faceDownShaman())
	if got := chose(t, pin, decide(t, p, pin)); got != "Cast Arcane Signet" {
		t.Fatalf("the plan window casts %q, want Arcane Signet", got)
	}
	in := flipWindow(t, extra)
	return decide(t, p, in), in
}

// #10088: the flip's {1} is the Island the plan kept for Ornithopter, so
// it waits for the Signet to resolve. With the switch off it is taken.
func TestFaceUpWaitsWhileItWouldStrandThePlan(t *testing.T) {
	d, in := planThenFlip(t, heuristic.DefaultConfig(), 0)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("the bot chose %q (%s), want a pass: the flip spends the Island Ornithopter needs", got, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.FaceUpWaitsForMain = false
	if d, in := planThenFlip(t, off, 0); chose(t, in, d) != flipLabel {
		t.Errorf("with the switch off the bot chose %q (%s), want the flip: the test shows no difference", chose(t, in, d), d.Reason)
	}
}

// With a spare Forest the plan stays payable, and the flip is taken now.
func TestFaceUpIsTakenWhenThePlanStaysPayable(t *testing.T) {
	d, in := planThenFlip(t, heuristic.DefaultConfig(), 1)
	if got := chose(t, in, d); got != flipLabel {
		t.Errorf("the bot chose %q (%s), want the flip: a spare Forest pays it", got, d.Reason)
	}
}
