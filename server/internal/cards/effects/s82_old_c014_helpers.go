package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_c014_helpers.go — the as-turned-face-up choice (S82 gap batch c014,
// #5555).

// AsTurnedFaceUpChoosing adds "As this creature enters or is turned face up,
// it becomes your choice of ..." to a morph declaration (CR 614.12, CR 708.11):
// the card's entry hook (Spec.AsEnters, ChooseOptionAsEnters) asks `words` once as
// it enters, and this asks the same question again as it turns face up, on every
// route up. `ac` is copied, never modified.
func AsTurnedFaceUpChoosing(ac game.AlternativeCost, label string, words ...string) game.AlternativeCost {
	if ac.FaceDown == nil {
		panic("effects.AsTurnedFaceUpChoosing: " + ac.Key + " is not a face-down cast")
	}
	fd := *ac.FaceDown
	fd.AsTurnedFaceUpChoice = &game.AsTurnedFaceUpChoice{
		Question: label + " — choose " + joinOr(words),
		Words:    append([]string(nil), words...),
	}
	ac.FaceDown = &fd
	return ac
}
