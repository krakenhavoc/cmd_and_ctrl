package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f073_helpers.go — the Bling token The Crafter makes (S82 gap7
// batch f073, #6479). It lives in the core because the token catalog lists it.

// BlingEquipmentToken is the Equipment token The Crafter creates: "an
// equipment token named Bling with 'Equipped creature gets +1/+0' and
// 'Equip {1}'".
func BlingEquipmentToken() game.Card { return TokenFromCatalog(printedBlingEquipmentToken) }

// printedBlingEquipmentToken is the catalog's entry for Bling. No token card
// was printed for it: the template follows The Crafter's oracle text. Its
// slug is an on-disk identity and is never renamed.
func printedBlingEquipmentToken() TokenTemplate {
	return TokenTemplate{
		Slug: "bling-equipment",
		Card: game.Card{
			Name:     "Bling",
			TypeLine: "Token Artifact — Equipment",
		},
		Text:      "Equipped creature gets +1/+0.\nEquip {1}",
		Static:    []game.StaticAbility{PumpAttached(1, 0)},
		Activated: ActivatedShapes([]ActivatedAbility{EquipAbility("{1}")}),
	}
}
