package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f075_helpers.go — the Scythe token The Keeper of Four Scythes makes (S82 gap7
// batch f075, #6479). It lives in the core because the token catalog lists it.

// ScytheEquipmentToken is the Equipment token The Keeper of Four Scythes creates: "an
// equipment token named Scythe with 'Equipped creature gets +1/+1' and
// 'Equip {2}'".
func ScytheEquipmentToken() game.Card { return TokenFromCatalog(printedScytheEquipmentToken) }

// printedScytheEquipmentToken is the catalog's entry for Scythe. No token card
// was printed for it: the template follows The Keeper of Four Scythes's oracle text. Its
// slug is an on-disk identity and is never renamed.
func printedScytheEquipmentToken() TokenTemplate {
	return TokenTemplate{
		Slug: "scythe-equipment",
		Card: game.Card{
			Name:     "Scythe",
			TypeLine: "Token Artifact — Equipment",
		},
		Text:      "Equipped creature gets +1/+1.\nEquip {2}",
		Static:    []game.StaticAbility{PumpAttached(1, 1)},
		Activated: ActivatedShapes([]ActivatedAbility{EquipAbility("{2}")}),
	}
}
