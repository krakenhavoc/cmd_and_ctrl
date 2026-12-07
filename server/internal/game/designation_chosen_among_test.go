package game

import "testing"

// designation_chosen_among_test.go — S8-33 (#6479): the gate on one
// ability of a "choose two abilities for it to gain" list.

func TestChosenOptionAmongIsActiveForEachWordOfTheAnswer(t *testing.T) {
	answer := "Equip costs" + ChosenOptionSeparator + "Haste"
	c := Card{ChosenOption: answer}
	for word, want := range map[string]bool{
		"Equip costs": true,
		"Haste":       true,
		"Pump":        false,
		"Equip":       false, // a part, never a prefix
		"":            false,
	} {
		if got := ChosenOptionAmong(word).Active(c); got != want {
			t.Errorf("ChosenOptionAmong(%q) on %q = %v, want %v", word, answer, got, want)
		}
	}
	if ChosenOptionAmong("Haste").Active(Card{}) {
		t.Error("an unanswered prompt switched an ability on")
	}
	if !ChosenOptionAmong("Haste").IsGate() {
		t.Error("ChosenOptionAmong is not a gate")
	}
	// The exact-match gate is unchanged: the joined answer is not one word.
	if ChosenOptionIs("Haste").Active(c) {
		t.Error("ChosenOptionIs matched one part of a joined answer")
	}
}
