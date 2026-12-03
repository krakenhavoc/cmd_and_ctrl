package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaheira, Harper Emissary — Legendary Creature — Human Elf Druid {1}{G},
// 2/3 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479):
//
//	"Specialize {2}
//	 Hexproof from artifacts and enchantments"
//
// Specialize is S7-07 (specialize.go): {2}, discard a card, sorcery speed;
// the card perpetually becomes the specialized Jaheira of the discarded
// card's color (white Heroic, blue Insightful, black Ruthless, red Stirring,
// green Merciful), filed below from the dump's own records. Hexproof from
// card types is the quality grammar protection shares.
//
// No simplification.
func init() {
	const oracle = "e63f78a6-3e38-4904-ae76-b2447e4dae3c"
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Jaheira, Harper Emissary",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof from artifacts", "hexproof from enchantments"},
		Activated:       []effects.ActivatedAbility{effects.Specialize("{2}")},
	})
	effects.RegisterSpecializeFamily(oracle, jaheiraHarperEmissaryForms, map[string]string{
		"W": "Jaheira, Heroic Harper",
		"U": "Jaheira, Insightful Harper",
		"B": "Jaheira, Ruthless Harper",
		"R": "Jaheira, Stirring Harper",
		"G": "Jaheira, Merciful Harper",
	})
}

// jaheiraHarperEmissaryForms are the five specialized Jaheiras as the dump
// prints them (TestSpecializeFamiliesMatchTheDump).
const jaheiraHarperEmissaryForms = `[
		{
			"id": "6b0dd028-0107-4c49-854f-72bde6890add",
			"oracle_id": "2ec14744-e633-4939-8047-7db447059fe8",
			"name": "Jaheira, Heroic Harper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Druid",
			"mana_cost": "{1}{G}{W}",
			"cmc": 3.0,
			"colors": [
				"G",
				"W"
			],
			"color_identity": [
				"G",
				"W"
			],
			"keywords": [
				"Hexproof from",
				"Hexproof"
			],
			"oracle_text": "Hexproof from artifacts and enchantments\nWhen this creature specializes, destroy up to one target artifact or enchantment. Put a +1/+1 counter on each of up to two other target creatures.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "232d6a0b-1026-484f-ba48-f45920cb4f32",
			"oracle_id": "ba4721ba-a14d-43f0-9ee8-619e3f93666a",
			"name": "Jaheira, Insightful Harper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Druid",
			"mana_cost": "{1}{G}{U}",
			"cmc": 3.0,
			"colors": [
				"G",
				"U"
			],
			"color_identity": [
				"G",
				"U"
			],
			"keywords": [
				"Hexproof from",
				"Hexproof",
				"Scry"
			],
			"oracle_text": "Hexproof from artifacts and enchantments\nWhen this creature specializes, destroy up to one target artifact or enchantment. Scry 2.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "25629956-02b4-41b1-b80b-b28c84015214",
			"oracle_id": "115d153e-4bdc-4fd6-81f8-0d77db7f657a",
			"name": "Jaheira, Merciful Harper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Druid",
			"mana_cost": "{1}{G}{G}",
			"cmc": 3.0,
			"colors": [
				"G"
			],
			"color_identity": [
				"G"
			],
			"keywords": [
				"Hexproof from",
				"Hexproof"
			],
			"oracle_text": "Hexproof from artifacts and enchantments\nWhen this creature specializes, destroy up to one target artifact or enchantment. You gain 4 life.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "2ab5f191-9c2c-4a6a-bda7-58dd818ad88a",
			"oracle_id": "5d86f79f-9982-4c89-ad8b-4d59fd76c940",
			"name": "Jaheira, Ruthless Harper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Druid",
			"mana_cost": "{1}{B}{G}",
			"cmc": 3.0,
			"colors": [
				"B",
				"G"
			],
			"color_identity": [
				"B",
				"G"
			],
			"keywords": [
				"Hexproof from",
				"Hexproof"
			],
			"oracle_text": "Hexproof from artifacts and enchantments\nWhen this creature specializes, destroy up to one target artifact or enchantment. Each opponent loses 3 life.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "c03f1096-740b-40ce-bb3b-534bff9ac852",
			"oracle_id": "1551e394-da71-460b-8878-812eb60506a6",
			"name": "Jaheira, Stirring Harper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Druid",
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
				"Hexproof from",
				"Hexproof"
			],
			"oracle_text": "Hexproof from artifacts and enchantments\nWhen this creature specializes, destroy up to one target artifact or enchantment. You get a one-time boon with \"When you cast a creature spell, it perpetually gets +1/+0 and gains haste.\"",
			"power": "3",
			"toughness": "4"
		}
	]`
