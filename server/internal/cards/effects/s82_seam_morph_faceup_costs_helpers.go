package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_morph_faceup_costs_helpers.go — S82 morph costs that are a
// discard or a return, and Vesuvan Shapeshifter's copy that lasts until it
// is turned face down (#5580, #5553, #5517).

// MorphDiscard is "Morph—Discard a card" (Gathan Raiders, CR 702.37a/e):
// morph whose morph cost is discarding a card from the controller's hand
// (game.FaceDownCast.FaceUpDiscard).
func MorphDiscard() game.AlternativeCost {
	ac := faceDownCast("morph", "Morph", game.FaceDownMorphed, "", false)
	ac.FaceDown.FaceUpDiscard = true
	return ac
}

// MorphDiscardSubtype is "Morph—Discard a <subtype> card" (Putrid Raptor's
// Zombie card, CR 702.37a/e): MorphDiscard narrowed to a card with that
// subtype (game.FaceDownCast.FaceUpDiscardSubtype).
func MorphDiscardSubtype(subtype string) game.AlternativeCost {
	ac := MorphDiscard()
	ac.FaceDown.FaceUpDiscardSubtype = subtype
	return ac
}

// MorphReturn is "Morph—Return <n> <subtype>s you control to their owner's
// hand" (Fathom Seer's two Islands, CR 702.37a/e): morph whose morph cost is
// returning that many permanents with that land subtype
// (game.FaceDownCast.FaceUpReturn).
func MorphReturn(subtype string, n int) game.AlternativeCost {
	ac := faceDownCast("morph", "Morph", game.FaceDownMorphed, "", false)
	ac.FaceDown.FaceUpReturn = &game.FaceUpReturnCost{Subtype: subtype, Count: n}
	return ac
}

// MorphSacrifice is "Morph—Sacrifice two Mountains" (Skirk Volcanist):
// MorphReturn's pick of n permanents with the subtype, sacrificed as the
// cost instead of returned (FaceUpReturnCost.Sacrifice).
func MorphSacrifice(subtype string, n int) game.AlternativeCost {
	ac := MorphReturn(subtype, n)
	ac.FaceDown.FaceUpReturn.Sacrifice = true
	return ac
}

// AsTurnedFaceUpMayCopy adds "As this creature ... is turned face up, you
// may choose another creature on the battlefield. If you do, until this
// creature is turned face down, it becomes a copy of that creature, except
// it has <grant>" (Vesuvan Shapeshifter, CR 614.1e, 708.11) to a morph
// declaration. `grant` is an AbilityGrant key the card registers.
func AsTurnedFaceUpMayCopy(ac game.AlternativeCost, grant string) game.AlternativeCost {
	if ac.FaceDown == nil {
		panic("effects.AsTurnedFaceUpMayCopy: " + ac.Key + " is not a face-down cast")
	}
	fd := *ac.FaceDown
	fd.AsTurnedFaceUpMayCopy = &game.AsTurnedFaceUpCopy{Grant: grant}
	ac.FaceDown = &fd
	return ac
}

// EntersAsCopyOfUntilTurnedFaceDown is EntersAsCopyOf for "As this
// creature enters, you may choose <candidates>. If you do, until this
// creature is turned face down, it becomes a copy of that creature"
// (Vesuvan Shapeshifter). The copy lands as an entry copy does, and the
// engine re-files it under game.UntilTurnedFaceDown once the permanent has
// its entry stamp.
func EntersAsCopyOfUntilTurnedFaceDown(
	name string,
	candidates func(g *game.Game, controller uuid.UUID, self uuid.UUID) []uuid.UUID,
	except func(ev *game.ReplacementEvent, v *game.PrintedValues, g *game.Game, source *game.Card),
) game.ReplacementEffect {
	r := EntersAsCopyOf(name, candidates, except)
	r.RowLabel = "May enter as a copy of another creature until it is turned face down."
	r.CopySelector.UntilTurnedFaceDown = true
	return r
}
