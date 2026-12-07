package effects

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// copy_exceptions.go — S8-23 (#6479): copy exceptions that take one of
// the original's own abilities away (CR 707.9b).
//
// "Create a token that's a copy of this, except it doesn't have this
// ability" (Inchblade Companion) and "a token copy of this except it
// lacks this ability" (Mirrored Lotus's reflect) leave one row of the
// copied definition out of the copy's copiable values
// (game.Card.CopyLostAbilities): the row is gone from the token from the
// moment it exists, and a copy of the token lacks it too.

// ExceptLacksOwnAbility is a CreateTokenCopy.Except that leaves out row
// `row` of the copied definition's `slot` (game.AbilitySlotTriggered,
// AbilitySlotReplacement, AbilitySlotActivated, or AbilitySlotAsEnters
// with row 0 for the card's "as this enters" clause).
func ExceptLacksOwnAbility(slot string, row int) func(t *game.Card) {
	return func(t *game.Card) {
		r := game.OwnAbilityRemoval{Slot: slot, Row: row}
		if !slices.Contains(t.CopyLostAbilities, r) {
			t.CopyLostAbilities = append(t.CopyLostAbilities, r)
		}
	}
}
