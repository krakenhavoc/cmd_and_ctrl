package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f263_helpers.go — The Keeper of the Yellow Hat (S82 gap7 batch f263, #6479).
// The token lives in the core because the token catalog lists it.

// YellowHatEquipmentToken is the token The Keeper of the Yellow Hat creates: "a
// legendary artifact equipment token named Yellow Hat with equip {2} and 'Equipped
// creature gets +4/+4 and gains lifelink.'"
func YellowHatEquipmentToken() game.Card { return TokenFromCatalog(printedYellowHatEquipmentToken) }

// printedYellowHatEquipmentToken is the catalog's entry for the Yellow Hat. No token card was
// printed for it: the template follows the Keeper's oracle text. Its slug is an on-disk identity
// and is never renamed.
func printedYellowHatEquipmentToken() TokenTemplate {
	return TokenTemplate{
		Slug: "yellow-hat-equipment",
		Card: game.Card{
			Name:     "Yellow Hat",
			TypeLine: "Token Legendary Artifact — Equipment",
		},
		Text:      "Equipped creature gets +4/+4 and has lifelink.\nEquip {2}",
		Static:    []game.StaticAbility{PumpAttached(4, 4), GrantToAttached("lifelink")},
		Activated: ActivatedShapes([]ActivatedAbility{EquipAbility("{2}")}),
	}
}

// IsWithinYourFirstTurns reports whether it is player's own turn and the first n turns they have
// begun this game (extra turns count, as for Serra Avenger): "you can't cast this during your first
// seven turns of the game".
func IsWithinYourFirstTurns(g *game.Game, player uuid.UUID, n int) bool {
	mine := g.Turn.ActiveSeat >= 0 && g.Turn.ActiveSeat < len(g.Seats) &&
		g.Seats[g.Turn.ActiveSeat].ID == player
	return mine && g.TurnsBegunFor(player) <= n
}
