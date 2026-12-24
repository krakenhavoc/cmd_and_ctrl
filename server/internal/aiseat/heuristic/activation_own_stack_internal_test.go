package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_own_stack_internal_test.go, #7671: the judged windows of the
// issue under each switch, and the boards each rule must leave alone.

const (
	hallOnReborn       = "Hall of Heliod's Generosity: {1}{W}, {T}: Put target enchantment card from your graveyard on top of your library. targeting The Eldest Reborn"
	reclamationOnCard  = "Phyrexian Reclamation: {1}{B}, Pay 2 life: Return target creature card from your graveyard to your hand. targeting Whispering Snitch"
	wolfwillowForAWolf = "Wolfwillow Haven: {4}{G}, Sacrifice this Aura: Create a 2/2 green Wolf creature token. Activate only during your turn."
)

func TestActivationWaitsForTheBotsOwnStack(t *testing.T) {
	off := DefaultConfig()
	off.ActivationWaitsForOwnStack = false
	for id, was := range map[string]string{
		"judged-4e0f3401-2616-s0": hallOnReborn,
		"judged-59d8b5d2-1788-s3": reclamationOnCard,
		"judged-5e4b7440-754-s1":  wolfwillowForAWolf,
	} {
		in := loadStrengthInput(t, id)
		if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
			t.Errorf("%s: chose %q, want to let the bot's own item resolve", id, got)
		}
		if got := decideLabel(t, off, in); got != was {
			t.Errorf("%s, switch off: chose %q, want %q as before", id, got, was)
		}
	}
}

// An opponent's item on the stack may be what the activation answers.
func TestActivationNotHeldWithAnOpponentsItem(t *testing.T) {
	in := loadStrengthInput(t, "judged-59d8b5d2-1788-s3")
	in.View.StackItems = append([]protocol.StackItemView(nil), in.View.StackItems...)
	in.View.StackItems = append(in.View.StackItems, protocol.StackItemView{
		ID: "theirs", Kind: "triggered", Controller: in.View.Seats[0].ID, Label: "Their trigger",
	})
	if got := decideLabel(t, DefaultConfig(), in); got != reclamationOnCard {
		t.Errorf("chose %q, want %q as before", got, reclamationOnCard)
	}
}

// A card put on top of the library in response to the bot's own draw is
// the card drawn, so that activation is not held. In the main phase, since
// the window's draw step holds a priced activation for the main phase.
func TestLibraryTopNotHeldUnderTheBotsOwnDraw(t *testing.T) {
	in := loadStrengthInput(t, "judged-4e0f3401-2616-s0")
	in.View.Turn.Phase, in.View.Turn.Step = "precombat_main", "precombat_main"
	in.View.Stack.Cards = nil
	item := protocol.StackItemView{ID: "item", Kind: "triggered", Controller: in.View.StackItems[0].Controller}
	for text, want := range map[string]string{
		"Draw a card": hallOnReborn,
		"Investigate": "Pass priority",
	} {
		item.Label = text
		in.View.StackItems = []protocol.StackItemView{item}
		if got := decideLabel(t, DefaultConfig(), in); got != want {
			t.Errorf("under %q: chose %q, want %q", text, got, want)
		}
	}
}

// A token row is held only for an item that adds mana or cards: a pump of
// the bot's team on the stack is better with the token out.
func TestTokenRowNotHeldForAnItemThatAddsNothing(t *testing.T) {
	in := loadStrengthInput(t, "judged-5e4b7440-754-s1")
	in.View.StackItems = []protocol.StackItemView{{
		ID: "pump", Kind: "triggered", Controller: in.View.StackItems[0].Controller, Label: "Creatures you control get +1/+1 until end of turn",
	}}
	if got := decideLabel(t, DefaultConfig(), in); got != wolfwillowForAWolf {
		t.Errorf("chose %q, want %q as before", got, wolfwillowForAWolf)
	}
}
