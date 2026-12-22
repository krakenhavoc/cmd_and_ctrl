package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// impulse_pick_test.go is #7294's Config.ImpulsePickPlayable
// (impulse_pick.go), from #3615 judged29's two Florian windows.

const florianPick = "Florian, Voldaren Scion — exile one of those cards (you may play it this turn); the rest go on the bottom in a random order: choose "

// TestFlorianExilesSolRingWithTwoManaUp pins judged-5ae88e3b-1762-s2:
// two lands untapped in main 2, and the look held Sol Ring beside Demon of
// Fate's Design (6). The Demon took the tutor price and was exiled, never
// to be cast.
func TestFlorianExilesSolRingWithTwoManaUp(t *testing.T) {
	const id = "judged-5ae88e3b-1762-s2"
	if got := pickedLabel(t, DefaultConfig(), id); got != florianPick+"Sol Ring" {
		t.Fatalf("with ImpulsePickPlayable Florian exiled %q, want Sol Ring", got)
	}
	off := DefaultConfig()
	off.ImpulsePickPlayable = false
	if got := pickedLabel(t, off, id); got != florianPick+"Demon of Fate's Design" {
		t.Fatalf("without ImpulsePickPlayable Florian exiled %q, want the Demon (the window as played)", got)
	}
}

// TestFlorianExilesALandWithEverythingTapped pins judged-d088ae78-1632-s0:
// every mana source tapped and a land drop left, so a land is the only card
// of the look the bot can play. It exiled The Lord of Pain (5).
func TestFlorianExilesALandWithEverythingTapped(t *testing.T) {
	const id = "judged-d088ae78-1632-s0"
	got := pickedLabel(t, DefaultConfig(), id)
	if got != florianPick+"Swamp" && got != florianPick+"Mountain" {
		t.Fatalf("with ImpulsePickPlayable Florian exiled %q, want a land", got)
	}
	off := DefaultConfig()
	off.ImpulsePickPlayable = false
	if got := pickedLabel(t, off, id); got != florianPick+"The Lord of Pain" {
		t.Fatalf("without ImpulsePickPlayable Florian exiled %q, want The Lord of Pain (the window as played)", got)
	}
}

// TestImpulseWordingIsThisTurnOnly: a next-turn grant and Expressive
// Iteration's bottom pick keep the tutor price.
func TestImpulseWordingIsThisTurnOnly(t *testing.T) {
	for reason, want := range map[string]bool{
		"Florian, Voldaren Scion — exile one of those cards (you may play it this turn); the rest go on the bottom in a random order": true,
		"Party Thrasher — choose one of the exiled cards; this turn you may play it":                                                  true,
		"Tectonic Giant — choose one of them (you may play it until the end of your next turn)":                                       false,
		"Expressive Iteration — put one of them on the bottom of your library (the other is exiled, and you may play it this turn)":   false,
	} {
		if got := isImpulseThisTurn(&protocol.PendingChoiceView{Reason: reason}); got != want {
			t.Errorf("%q: this-turn impulse %v, want %v", reason, got, want)
		}
	}
}
