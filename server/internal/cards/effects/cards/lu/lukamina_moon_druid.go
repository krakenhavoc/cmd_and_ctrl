package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lukamina, Moon Druid — Legendary Creature — Human Druid {2}{G}, 2/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479):
//
//	"Wild Shape — Specialize {3}. Activate only if you control six or more
//	 lands.
//	 When Lukamina, Moon Druid enters, if you cast it, seek a land card with a
//	 basic land type."
//
// Specialize is S7-07 (specialize.go) with the ability's own activation
// condition; the five specialized Lukaminas are filed below from the dump's own
// records. "If you cast it" is the entering permanent's cast provenance (CR
// 603.4); the seek (S7-03) reads a land card with a basic land type, so a Forest
// or a Snow-Covered Plains qualifies and a Command Tower does not.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "10ef0ff6-60aa-43f7-9daa-e87aa62b28b6",
		Name:         "Lukamina, Moon Druid",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1, TutorsLandToHand: 1},
		Activated:    []effects.ActivatedAbility{effects.LukaminaWildShape()},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventETB},
			Enters:    true,
			AppliesTo: effects.AllOf(effects.Self, effects.GeologicalAppraiserWasCast),
			Key:       "Lukamina, Moon Druid — seek a land card with a basic land type",
			Effect:    effects.LukaminaSeekBasicTypedLand,
		}},
	})
	effects.RegisterSpecializeFamily("10ef0ff6-60aa-43f7-9daa-e87aa62b28b6", lukaminaMoonDruidForms, map[string]string{
		"W": "Lukamina, Hawk Form",
		"U": "Lukamina, Crocodile Form",
		"B": "Lukamina, Scorpion Form",
		"R": "Lukamina, Wolf Form",
		"G": "Lukamina, Bear Form",
	})
}

// lukaminaMoonDruidForms are the five specialized Lukaminas as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const lukaminaMoonDruidForms = `[
		{
			"id": "e9a11811-ed74-4a5f-b80a-e74fb31e7e7c",
			"oracle_id": "02374eee-d408-4ef5-b057-d2e158e3b0cb",
			"name": "Lukamina, Hawk Form",
			"layout": "normal",
			"type_line": "Legendary Creature — Bird Druid",
			"mana_cost": "{2}{G}{W}",
			"cmc": 4.0,
			"colors": [
				"G",
				"W"
			],
			"color_identity": [
				"G",
				"W"
			],
			"keywords": [
				"Flying",
				"Lifelink"
			],
			"oracle_text": "Flying, lifelink\nWhen Lukamina, Hawk Form dies, it unspecializes. If it unspecializes this way, return it to the battlefield tapped.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "df1f6be7-9aa0-42c5-b656-9f46e33af706",
			"oracle_id": "56cb1a5d-4256-467c-a185-8f3d31030158",
			"name": "Lukamina, Crocodile Form",
			"layout": "normal",
			"type_line": "Legendary Creature — Crocodile Druid",
			"mana_cost": "{2}{G}{U}",
			"cmc": 4.0,
			"colors": [
				"G",
				"U"
			],
			"color_identity": [
				"G",
				"U"
			],
			"oracle_text": "When this creature specializes, tap target nonland permanent an opponent controls. That permanent doesn't untap during its controller's untap step for as long as you control Lukamina, Crocodile Form.\nWhen Lukamina, Crocodile Form dies, it unspecializes. If it unspecializes this way, return it to the battlefield tapped.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "c33634f8-deb3-4dc3-a9d7-932916e6d33b",
			"oracle_id": "c2783db6-33a2-4f8f-a50d-63566bf74d58",
			"name": "Lukamina, Scorpion Form",
			"layout": "normal",
			"type_line": "Legendary Creature — Scorpion Druid",
			"mana_cost": "{2}{B}{G}",
			"cmc": 4.0,
			"colors": [
				"B",
				"G"
			],
			"color_identity": [
				"B",
				"G"
			],
			"keywords": [
				"Deathtouch"
			],
			"oracle_text": "Deathtouch\nLukamina, Scorpion Form must be blocked if able.\nWhen Lukamina, Scorpion Form dies, it unspecializes. If it unspecializes this way, return it to the battlefield tapped.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "4501c6a1-37b8-4009-9c9b-69f0661ca730",
			"oracle_id": "e0157b20-172e-4656-a70d-bb00510302fa",
			"name": "Lukamina, Wolf Form",
			"layout": "normal",
			"type_line": "Legendary Creature — Wolf Druid",
			"mana_cost": "{2}{R}{G}",
			"cmc": 4.0,
			"colors": [
				"G",
				"R"
			],
			"color_identity": [
				"G",
				"R"
			],
			"keywords": [
				"Menace"
			],
			"oracle_text": "Menace\nWhenever this creature specializes or attacks, create a 2/2 green Wolf creature token.\nWhen Lukamina, Wolf Form dies, it unspecializes. If it unspecializes this way, return it to the battlefield tapped.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "2fec673f-3dc6-4626-916d-f2a959791295",
			"oracle_id": "f5f80c00-464b-4758-897a-b0c5ebfc7488",
			"name": "Lukamina, Bear Form",
			"layout": "normal",
			"type_line": "Legendary Creature — Bear Druid",
			"mana_cost": "{2}{G}{G}",
			"cmc": 4.0,
			"colors": [
				"G"
			],
			"color_identity": [
				"G"
			],
			"keywords": [
				"Trample"
			],
			"oracle_text": "Trample\nOther creatures you control get +1/+1 and have trample.\nWhen Lukamina, Bear Form dies, it unspecializes. If it unspecializes this way, return it to the battlefield tapped.",
			"power": "4",
			"toughness": "4"
		}
	]`
