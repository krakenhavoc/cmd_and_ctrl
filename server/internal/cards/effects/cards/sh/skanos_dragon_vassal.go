package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skanos, Dragon Vassal — Legendary Creature — Dragon Ranger {4}{G}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g002, #6479):
//
//	"Specialize {4}
//	 Whenever Skanos, Dragon Vassal attacks, another target attacking creature
//	 gets +X/+0 until end of turn, where X is Skanos's power."
//
// The specialized Vassals' attack trigger with no rider (OldF089SkanosAttack):
// X is Skanos's power as the ability resolves, or its last-known power if it
// has left (CR 608.2h). The five specialized Skanos cards are filed below from
// the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6490fca8-6362-4175-b63a-28941e79c60b",
		Name:         "Skanos, Dragon Vassal",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{4}")},
		Triggered: []game.TriggeredAbility{
			effects.OldF089SkanosAttack("Skanos, Dragon Vassal — another target attacking creature gets +X/+0 until end of turn", "", false),
		},
	})
	effects.RegisterSpecializeFamily("6490fca8-6362-4175-b63a-28941e79c60b", skanosDragonVassalForms, map[string]string{
		"W": "Skanos, White Dragon Vassal",
		"U": "Skanos, Blue Dragon Vassal",
		"B": "Skanos, Black Dragon Vassal",
		"R": "Skanos, Red Dragon Vassal",
		"G": "Skanos, Green Dragon Vassal",
	})
}

// skanosDragonVassalForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const skanosDragonVassalForms = `[
		{
			"id": "d3a776df-de88-42c3-a7fd-babe9f925fd5",
			"oracle_id": "26bf02c8-4478-4a18-8e40-793041030b98",
			"name": "Skanos, Green Dragon Vassal",
			"layout": "normal",
			"type_line": "Legendary Creature — Dragon Ranger",
			"mana_cost": "{4}{G}{G}",
			"cmc": 6.0,
			"colors": [
				"G"
			],
			"color_identity": [
				"G"
			],
			"keywords": [
				"Vigilance"
			],
			"oracle_text": "Vigilance\nWhenever Skanos, Green Dragon Vassal attacks, untap another target attacking creature. It gets +X/+0 until end of turn, where X is Skanos's power.",
			"power": "6",
			"toughness": "6"
		},
		{
			"id": "1a0be170-3734-4de1-8748-5bfd02dbb073",
			"oracle_id": "6a421d7e-94e1-458e-a12a-5fcb46f0bcce",
			"name": "Skanos, Red Dragon Vassal",
			"layout": "normal",
			"type_line": "Legendary Creature — Dragon Ranger",
			"mana_cost": "{4}{R}{G}",
			"cmc": 6.0,
			"colors": [
				"G",
				"R"
			],
			"color_identity": [
				"G",
				"R"
			],
			"keywords": [
				"First strike"
			],
			"oracle_text": "First strike\nWhenever Skanos, Red Dragon Vassal attacks, another target attacking creature gains first strike and gets +X/+0 until end of turn, where X is Skanos's power.",
			"power": "5",
			"toughness": "5"
		},
		{
			"id": "5c2fd980-65d8-461c-a836-c32df3afebb4",
			"oracle_id": "a49f5823-23dd-497a-a557-3477fe764a72",
			"name": "Skanos, Blue Dragon Vassal",
			"layout": "normal",
			"type_line": "Legendary Creature — Dragon Ranger",
			"mana_cost": "{4}{G}{U}",
			"cmc": 6.0,
			"colors": [
				"G",
				"U"
			],
			"color_identity": [
				"G",
				"U"
			],
			"keywords": [
				"Flying"
			],
			"oracle_text": "Flying\nWhenever Skanos, Blue Dragon Vassal attacks, another target attacking creature gains flying and gets +X/+0 until end of turn, where X is Skanos's power.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "4eb04331-bd83-4543-a9b8-9212f95822d1",
			"oracle_id": "a5452a30-0661-4631-9620-cf669371a7aa",
			"name": "Skanos, White Dragon Vassal",
			"layout": "normal",
			"type_line": "Legendary Creature — Dragon Ranger",
			"mana_cost": "{4}{G}{W}",
			"cmc": 6.0,
			"colors": [
				"G",
				"W"
			],
			"color_identity": [
				"G",
				"W"
			],
			"keywords": [
				"Lifelink"
			],
			"oracle_text": "Lifelink\nWhenever Skanos, White Dragon Vassal attacks, another target attacking creature gains lifelink and gets +X/+0 until end of turn, where X is Skanos's power.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "f7e965f4-38f0-4ee6-a01c-d094f0ea0f41",
			"oracle_id": "fb01a94f-4d8d-471d-b8e7-dce232af073d",
			"name": "Skanos, Black Dragon Vassal",
			"layout": "normal",
			"type_line": "Legendary Creature — Dragon Ranger",
			"mana_cost": "{4}{B}{G}",
			"cmc": 6.0,
			"colors": [
				"B",
				"G"
			],
			"color_identity": [
				"B",
				"G"
			],
			"keywords": [
				"Menace"
			],
			"oracle_text": "Menace\nWhenever Skanos, Black Dragon Vassal attacks, another target attacking creature gains menace and gets +X/+0 until end of turn, where X is Skanos's power.",
			"power": "5",
			"toughness": "5"
		}
	]`
