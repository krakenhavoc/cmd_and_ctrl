package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_return_owed_test.go is #7784: CR 903.9a's question is answered
// no while the commander is owed a return to the battlefield, by a delayed
// end-step return (Disorder in the Court) or a waiting dies trigger that
// returns it (Supernatural Stamina, undying).

func owedReturnDecision(t *testing.T, cfg heuristic.Config, opts ...viewOpt) string {
	t.Helper()
	opts = append([]viewOpt{
		withTurn(5, 1, "precombat_main"),
		withExile(protocol.CardView{InstanceID: cardID(9), Name: "Mirko, Obsessive Theorist", Owner: seatID(0).String(),
			TypeLine: "Legendary Creature — Vampire Detective", IsCommander: true}),
		withChoice(protocol.PendingChoiceView{
			ID: commanderReturnChoiceID, Kind: "commander_return",
			Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
			Source: cardID(9), Reason: "Mirko, Obsessive Theorist — put it into the command zone?",
		}),
	}, opts...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, opts...)
	in := input(0, v, []legal.Move{
		choiceMove(t, 0, commanderReturnChoiceID, "yes", map[string]any{"apply": true}),
		choiceMove(t, 0, commanderReturnChoiceID, "no", map[string]any{"apply": false}),
	}...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func withDelayed(d protocol.DelayedTriggerView) viewOpt {
	return func(v *protocol.GameView) { v.DelayedTriggers = append(v.DelayedTriggers, d) }
}

func withPendingTrigger(it protocol.StackItemView) viewOpt {
	return func(v *protocol.GameView) { v.PendingTriggers = append(v.PendingTriggers, it) }
}

// disorderReturn is seed 544007's delayed trigger: seat 1's Disorder in the
// Court will return the exiled cards, the commander among them.
func disorderReturn(controller int, label string) protocol.DelayedTriggerView {
	return protocol.DelayedTriggerView{
		ID: cardID(30), Controller: seatID(controller).String(), Source: cardID(31),
		Label: label, At: "end", Cards: []string{cardID(8), cardID(9)},
	}
}

func TestCommanderOwedAnEndStepReturnStaysInExile(t *testing.T) {
	d := disorderReturn(1, "Disorder in the Court — return the exiled cards tapped")
	if got := owedReturnDecision(t, heuristic.DefaultConfig(), withDelayed(d)); got != "no" {
		t.Errorf("a commander Disorder in the Court returns at the end step: chose %q, want no", got)
	}
	off := heuristic.DefaultConfig()
	off.CommanderAwaitsReturn = false
	if got := owedReturnDecision(t, off, withDelayed(d)); got != "yes" {
		t.Errorf("switch off: chose %q, want yes (the old answer)", got)
	}
}

func TestCommanderReturnIgnoresDelayedTriggersThatDoNotReturnIt(t *testing.T) {
	cases := map[string]protocol.DelayedTriggerView{
		// A goad ending names cards too, but returns nothing.
		"goad ending": disorderReturn(1, "goad — the goad ends"),
		// An opponent's return under its own control takes the commander.
		"under an opponent's control": disorderReturn(1, "Thief — return the exiled card to the battlefield under your control"),
		// A return that names other cards only.
		"other cards": {ID: cardID(30), Controller: seatID(1).String(), Label: "Flickerwisp — return the exiled card", At: "end", Cards: []string{cardID(8)}},
	}
	for name, d := range cases {
		if got := owedReturnDecision(t, heuristic.DefaultConfig(), withDelayed(d)); got != "yes" {
			t.Errorf("%s: chose %q, want yes", name, got)
		}
	}
	// The bot's own "under your control" return is its own commander back.
	own := disorderReturn(0, "Journey — return the exiled card to the battlefield under your control")
	if got := owedReturnDecision(t, heuristic.DefaultConfig(), withDelayed(own)); got != "no" {
		t.Errorf("its own return under its control: chose %q, want no", got)
	}
}

func TestCommanderWithAWaitingDiesReturnStaysInTheGraveyard(t *testing.T) {
	for _, label := range []string{
		"Supernatural Stamina — return it to the battlefield tapped under its owner's control",
		"Undying — return Mirko, Obsessive Theorist",
	} {
		it := protocol.StackItemView{ID: cardID(40), Kind: "triggered", Controller: seatID(0).String(), SourceCardID: cardID(9), Label: label}
		if got := owedReturnDecision(t, heuristic.DefaultConfig(), withPendingTrigger(it)); got != "no" {
			t.Errorf("%q waiting: chose %q, want no", label, got)
		}
	}
	// The commander's own dies trigger that returns something else is no
	// reason to stay, nor is another card's return-it trigger.
	for name, it := range map[string]protocol.StackItemView{
		"another card back": {ID: cardID(40), Kind: "triggered", SourceCardID: cardID(9), Label: "Mirko — return target creature card to your hand"},
		"another source":    {ID: cardID(40), Kind: "triggered", SourceCardID: cardID(8), Label: "Supernatural Stamina — return it to the battlefield tapped"},
	} {
		if got := owedReturnDecision(t, heuristic.DefaultConfig(), withPendingTrigger(it)); got != "yes" {
			t.Errorf("%s: chose %q, want yes", name, got)
		}
	}
}
