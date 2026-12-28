package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_offer_loop_test.go is #9254: with a Charismatic Conqueror on each
// side, declining its tap offer makes the Vampire that has the other one
// ask, and the precon deal 790545 declined until its wall.

// tapOffer is the i-th offer of the turn to seat 0, by the Conqueror
// `source` seat `from` controls, about a creature that has just entered: a
// new prompt and a new, differently named creature every time. Untapped,
// the creature holds off a lethal attack at 3 life; with threat false there
// is none.
func tapOffer(t *testing.T, p *heuristic.Policy, turn, i, from, source int, threat bool) string {
	t.Helper()
	choice := fmt.Sprintf("00000000-0000-4000-8000-%012d", 9254000000+turn*1000+i)
	entered := creature(fmt.Sprintf("00000000-0000-4000-9000-%012d", 9254000000+turn*1000+i), 0, fmt.Sprintf("Vampire %d", i), 1, 1, sick())
	me := newSeat(0)
	me.Life = 3
	cards := []protocol.CardView{creature(cardID(source), from, "Charismatic Conqueror", 0, 2), entered}
	if threat {
		cards = append(cards, creature(cardID(90), 1, "Colossus", 4, 4))
	}
	view := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2)},
		withTurn(turn, 1, "precombat_main"),
		withBattlefield(cards...),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "confirm", Chooser: seatID(0).String(), Source: cardID(source),
			Reason:     "Charismatic Conqueror — tap " + entered.Name + "?",
			AcceptTaps: entered.InstanceID, DeclineTokens: 1,
		}))
	in := input(0, view,
		choiceMove(t, 0, choice, "tap", map[string]any{"apply": true}),
		choiceMove(t, 0, choice, "decline", map[string]any{"apply": false}),
	)
	return chose(t, in, decide(t, p, in))
}

func TestTapOfferLoopStopsAfterTheCap(t *testing.T) {
	p := heuristic.New()
	for i := range 25 {
		if got := tapOffer(t, p, 12, i, 1, 70, true); got != "decline" {
			t.Fatalf("offer %d of the turn: %q, want decline (the blocker is worth more than a Vampire)", i+1, got)
		}
	}
	if got := tapOffer(t, p, 12, 25, 1, 70, true); got != "tap" {
		t.Fatalf("offer 26 of the turn: %q, want tap (the loop is stopped)", got)
	}
	// It stays stopped, by another Conqueror of the same player's too.
	if got := tapOffer(t, p, 12, 26, 1, 71, true); got != "tap" {
		t.Errorf("offer 27, by the same player's second Conqueror: %q, want tap", got)
	}
	// Another player's offers are their own count.
	if got := tapOffer(t, p, 12, 27, 2, 72, true); got != "decline" {
		t.Errorf("the first offer by another player's Conqueror: %q, want decline", got)
	}
	// A new turn starts the count again.
	if got := tapOffer(t, p, 13, 0, 1, 70, true); got != "decline" {
		t.Errorf("first offer of the next turn: %q, want decline", got)
	}
}

func TestTapOfferLoopNotStoppedWithTheSwitchOff(t *testing.T) {
	p := withConfig(func(c *heuristic.Config) { c.StopOptionalLoops = false })
	for i := range 40 {
		if got := tapOffer(t, p, 12, i, 1, 70, true); got != "decline" {
			t.Fatalf("offer %d with StopOptionalLoops off: %q, want decline", i+1, got)
		}
	}
}

// Taps the bot was glad to make are no loop, and count nothing.
func TestTapsTakenDoNotCountTowardsTheLoop(t *testing.T) {
	p := heuristic.New()
	for i := range 30 {
		if got := tapOffer(t, p, 12, i, 1, 70, false); got != "tap" {
			t.Fatalf("offer %d with nothing to block: %q, want tap", i+1, got)
		}
	}
	if got := tapOffer(t, p, 12, 30, 1, 70, true); got != "decline" {
		t.Errorf("after thirty taps, an offer for a needed blocker: %q, want decline", got)
	}
}
