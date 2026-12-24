package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edictOver is the bot's answer to "sacrifice a creature" over cards, with
// graveyard in its graveyard.
func edictOver(t *testing.T, on bool, graveyard []protocol.CardView, cards ...protocol.CardView) string {
	t.Helper()
	const id = "c-7615"
	seat := newSeat(0)
	seat.Graveyard.Cards, seat.Graveyard.Count = graveyard, len(graveyard)
	ch := protocol.PendingChoiceView{ID: id, Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Reason: "Sacrifice a creature", ChooseDestination: "sacrifice", ChooseMin: 1, ChooseMax: 1, Count: 1}
	in := input(0, newView([]protocol.PlayerView{seat, newSeat(1)},
		withTurn(6, 1, "precombat_main"), withBattlefield(cards...), withChoice(ch)))
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, id, c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.DeathsReadReturns = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func undeadButler() protocol.CardView {
	c := creature(cardID(1), 0, "Undead Butler", 2, 3)
	c.ManaCost = "{1}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile it", Dies: true,
		Purpose: &protocol.PurposeView{Fires: "self_dies", GraveyardReturn: &protocol.GraveyardReturnView{Kind: "creature", Cards: 1, ToHand: true}}}}
	return c
}

func plaguecrafter() protocol.CardView {
	c := creature(cardID(2), 0, "Plaguecrafter", 3, 2)
	c.ManaCost = "{2}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each player sacrifices a creature", Enters: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}}}
	return c
}

// judged-bac0c0dc-495-s3: with no creature card in the graveyard the
// Butler's death returns nothing, and the spent Plaguecrafter is what it
// returns later.
func TestAnEdictKeepsTheButlerWithNothingToReturn(t *testing.T) {
	if got := edictOver(t, false, nil, undeadButler(), plaguecrafter()); got != "Undead Butler" {
		t.Fatalf("switch off: gave up %q; the test no longer shows the difference", got)
	}
	if got := edictOver(t, true, nil, undeadButler(), plaguecrafter()); got != "Plaguecrafter" {
		t.Errorf("gave up %q, want the spent Plaguecrafter", got)
	}
	// Guard: with a creature card to return, the Butler's death pays.
	bear := []protocol.CardView{creature(cardID(9), 0, "Bear", 2, 2)}
	if got := edictOver(t, true, bear, undeadButler(), plaguecrafter()); got != "Undead Butler" {
		t.Errorf("gave up %q with a creature card in the graveyard, want the Butler", got)
	}
}

// A token leaves no card for the Butler to return, a card does: of two
// equal bodies the card goes.
func TestTheButlersFirstCardIsNoToken(t *testing.T) {
	token := creature(cardID(2), 0, "Zombie token", 2, 2)
	token.IsToken = true
	card := creature(cardID(3), 0, "Zombie card", 2, 2)
	if got := edictOver(t, false, nil, undeadButler(), token, card); got == "Zombie card" {
		t.Fatalf("switch off: gave up %q; the test no longer shows the difference", got)
	}
	if got := edictOver(t, true, nil, undeadButler(), token, card); got != "Zombie card" {
		t.Errorf("gave up %q, want the card the Butler can return", got)
	}
}
