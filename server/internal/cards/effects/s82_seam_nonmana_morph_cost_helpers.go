package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_seam_nonmana_morph_cost_helpers.go — the S82 sacrifice morph cost and
// the as-turned-face-up attach (#5458).

// MorphSacrificeAnother is "Morph—Sacrifice another creature" (Gift of
// Doom, CR 702.37a/e): morph whose morph cost is sacrificing a creature the
// controller controls other than the face-down permanent
// (game.FaceDownCast.FaceUpSacrificeAnotherCreature).
func MorphSacrificeAnother() game.AlternativeCost {
	ac := faceDownCast("morph", "Morph", game.FaceDownMorphed, "", false)
	ac.FaceDown.FaceUpSacrificeAnotherCreature = true
	return ac
}

// MorphPayLife is "Morph—Pay N life" (Zombie Cutthroat, CR 702.37a/e, CR 119.4):
// morph whose morph cost is paying `n` life instead of mana
// (game.FaceDownCast.FaceUpPayLife).
func MorphPayLife(n int) game.AlternativeCost {
	ac := faceDownCast("morph", "Morph", game.FaceDownMorphed, "", false)
	ac.FaceDown.FaceUpPayLife = n
	return ac
}

// AsTurnedFaceUpMayAttach adds "As this Aura is turned face up, you may
// attach it to a creature" (CR 708.11) to a morph declaration.
func AsTurnedFaceUpMayAttach(ac game.AlternativeCost) game.AlternativeCost {
	if ac.FaceDown != nil {
		fd := *ac.FaceDown
		fd.AsTurnedFaceUpMayAttach = true
		ac.FaceDown = &fd
	}
	return ac
}
