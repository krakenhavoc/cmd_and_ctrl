package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Karlach, Raging Tiefling — Legendary Creature — Tiefling Barbarian {1}{R},
// 2/2 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479):
//
//	"First strike
//	 Rage Beyond Death — Specialize {6}. You may also activate this ability
//	 if Karlach, Raging Tiefling is in your graveyard."
//
// Specialize is S7-07 (specialize.go): {6}, discard a card, sorcery speed;
// the card perpetually becomes the specialized Karlach of the discarded
// card's color (white Zealot, blue Spellrager, black Punisher, red
// Berserker, green Guardian), filed below from the dump's own records. The
// ability works from the battlefield and, as the card says, from the
// graveyard; a specialized Karlach that did it from there returns (the
// forms' first trigger). The parent also registers the bundle the returned
// Karlach perpetually gains, "This creature can't block."
//
// No simplification.
func init() {
	const oracle = "f40ddd57-ad75-477c-bfe6-1b0ca68b88b6"
	specialize := effects.Specialize("{6}")
	specialize.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Karlach, Raging Tiefling",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Grants:          []effects.AbilityGrant{effects.Gap7KarlachCantBlockBundle()},
		Activated:       []effects.ActivatedAbility{specialize},
	})
	effects.RegisterSpecializeFamily(oracle, karlachRagingTieflingForms, map[string]string{
		"W": "Karlach, Tiefling Zealot",
		"U": "Karlach, Tiefling Spellrager",
		"B": "Karlach, Tiefling Punisher",
		"R": "Karlach, Tiefling Berserker",
		"G": "Karlach, Tiefling Guardian",
	})
}

// karlachRagingTieflingForms are the five specialized Karlachs as the dump
// prints them (TestSpecializeFamiliesMatchTheDump).
const karlachRagingTieflingForms = `[
		{
			"id": "5328c835-f988-4943-a911-146723e04bd7",
			"oracle_id": "3c6f7139-f09b-42fa-add0-1f6f53b7e61f",
			"name": "Karlach, Tiefling Berserker",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Barbarian",
			"mana_cost": "{1}{R}{R}",
			"cmc": 3.0,
			"colors": [
				"R"
			],
			"color_identity": [
				"R"
			],
			"keywords": [
				"First strike",
				"Haste"
			],
			"oracle_text": "First strike, haste\nWhen this card specializes from your graveyard, return it from your graveyard to the battlefield. It perpetually gains \"This creature can't block.\"\nWhen this card specializes from any zone, target creature an opponent controls can't block this turn.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "502099d2-6471-4581-8171-fa9014f142fb",
			"oracle_id": "8dc48c0b-6531-482f-be80-d1101922a7c1",
			"name": "Karlach, Tiefling Guardian",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Barbarian",
			"mana_cost": "{1}{R}{G}",
			"cmc": 3.0,
			"colors": [
				"G",
				"R"
			],
			"color_identity": [
				"G",
				"R"
			],
			"keywords": [
				"First strike",
				"Haste"
			],
			"oracle_text": "First strike, haste\nWhen this card specializes from your graveyard, return it from your graveyard to the battlefield. It perpetually gains \"This creature can't block.\"\nWhen this card specializes from any zone, another target creature you control gets +4/+4 until end of turn.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "1f9897d6-04f0-4b2e-97c0-1aa8bbb7d127",
			"oracle_id": "2dfc72ed-d2d4-4f89-a459-39d06839a257",
			"name": "Karlach, Tiefling Punisher",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Barbarian",
			"mana_cost": "{1}{B}{R}",
			"cmc": 3.0,
			"colors": [
				"B",
				"R"
			],
			"color_identity": [
				"B",
				"R"
			],
			"keywords": [
				"First strike",
				"Haste"
			],
			"oracle_text": "First strike, haste\nWhen this card specializes from your graveyard, return it from your graveyard to the battlefield. It perpetually gains \"This creature can't block.\"\nWhen this card specializes from any zone, you may sacrifice a creature. If you do, you draw two cards and each opponent loses 2 life.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "1373d9c9-3b5a-4bd7-afe5-a3b780dd26f8",
			"oracle_id": "7a24b1ed-962b-42a6-b4dd-2979523050ff",
			"name": "Karlach, Tiefling Spellrager",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Barbarian",
			"mana_cost": "{1}{U}{R}",
			"cmc": 3.0,
			"colors": [
				"R",
				"U"
			],
			"color_identity": [
				"R",
				"U"
			],
			"keywords": [
				"Seek",
				"First strike",
				"Haste"
			],
			"oracle_text": "First strike, haste\nWhen this card specializes from your graveyard, return it from your graveyard to the battlefield. It perpetually gains \"This creature can't block.\"\nWhen this card specializes from any zone, seek an instant or sorcery card with mana value 3 or less. Until end of turn, you may cast that card without paying its mana cost.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "27506729-da1b-4e2c-9511-c8c70c90bdce",
			"oracle_id": "bffd6043-6bc6-4125-8df0-1c49e1a189cd",
			"name": "Karlach, Tiefling Zealot",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Barbarian",
			"mana_cost": "{1}{R}{W}",
			"cmc": 3.0,
			"colors": [
				"R",
				"W"
			],
			"color_identity": [
				"R",
				"W"
			],
			"keywords": [
				"First strike",
				"Haste"
			],
			"oracle_text": "First strike, haste\nWhen this card specializes from your graveyard, return it from your graveyard to the battlefield. It perpetually gains \"This creature can't block.\"\nWhen this card specializes from any zone, create a 2/2 white Knight creature token. Creatures you control get +1/+1 and gain haste until end of turn.",
			"power": "4",
			"toughness": "4"
		}
	]`
