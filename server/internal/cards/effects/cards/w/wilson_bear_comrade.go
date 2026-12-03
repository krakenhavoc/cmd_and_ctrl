package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wilson, Bear Comrade — Legendary Creature — Bear Warrior {1}{G}, 2/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f143, #6479):
//
//	"Reach, trample
//	 Ward {2}
//	 Specialize {4}"
//
// Ward {2} is the Ward trigger the other Wilsons use; Specialize is S7-07
// (specialize.go). The five specialized Wilsons are on develop (Subtle, Majestic,
// Fearsome, Ardent and Urbane Bear) and are filed below from the dump's own
// records.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1e283fbe-d235-45f9-a69f-1dfab6a5cc57",
		Name:            "Wilson, Bear Comrade",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "trample"},
		Activated:       []effects.ActivatedAbility{effects.Specialize("{4}")},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Wilson, Bear Comrade — ward {2}"),
		},
	})
	effects.RegisterSpecializeFamily("1e283fbe-d235-45f9-a69f-1dfab6a5cc57", wilsonBearComradeForms, map[string]string{
		"U": "Wilson, Subtle Bear",
		"G": "Wilson, Majestic Bear",
		"B": "Wilson, Fearsome Bear",
		"R": "Wilson, Ardent Bear",
		"W": "Wilson, Urbane Bear",
	})
}

// wilsonBearComradeForms are the five specialized Wilsons as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const wilsonBearComradeForms = `[
		{
			"id": "3b882768-d93c-48a9-9923-0c3047f73513",
			"oracle_id": "9b7a54d1-2bd3-423f-aebd-0285e3c6c7eb",
			"name": "Wilson, Subtle Bear",
			"layout": "normal",
			"type_line": "Legendary Creature — Bear Warrior",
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
				"Reach",
				"Trample",
				"Ward"
			],
			"oracle_text": "Reach, trample\nWard {2}\nWilson, Subtle Bear can't be blocked.\n{1}{G}{U}, Exile Wilson from your graveyard: Target creature you control perpetually gains \"This creature can't be blocked.\" Activate only as a sorcery.",
			"power": "3",
			"toughness": "3"
		},
		{
			"id": "40611bda-6655-4903-a4af-35513bd2ae80",
			"oracle_id": "c03efa9a-8107-4e2b-bf76-4924e491ade7",
			"name": "Wilson, Majestic Bear",
			"layout": "normal",
			"type_line": "Legendary Creature — Bear Warrior",
			"mana_cost": "{1}{G}{G}",
			"cmc": 3.0,
			"colors": [
				"G"
			],
			"color_identity": [
				"G"
			],
			"keywords": [
				"Reach",
				"Trample",
				"Ward"
			],
			"oracle_text": "Reach, trample\nWard {2}\n{1}{G}{G}, Exile Wilson from your graveyard: Target creature you control perpetually gets +1/+1 and gains reach, trample, and ward {2}. Activate only as a sorcery.",
			"power": "5",
			"toughness": "5"
		},
		{
			"id": "4be9aaf7-9d96-4287-8ac1-0100ec23bf8b",
			"oracle_id": "89b71cdd-30d3-4e09-bd38-ff05ea9818b1",
			"name": "Wilson, Fearsome Bear",
			"layout": "normal",
			"type_line": "Legendary Creature — Bear Warrior",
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
				"Reach",
				"Trample",
				"Menace",
				"Ward"
			],
			"oracle_text": "Menace, reach, trample\nWard {2}\n{1}{B}{G}, Exile Wilson, Fearsome Bear from your graveyard: Target creature you control perpetually gains menace. Activate only as a sorcery.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "c67edbe9-ee9f-41a7-b479-943392fbfbc5",
			"oracle_id": "2221d975-b782-4959-a02d-f4b24eae793a",
			"name": "Wilson, Ardent Bear",
			"layout": "normal",
			"type_line": "Legendary Creature — Bear Warrior",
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
				"Reach",
				"Trample",
				"Ward",
				"Double strike"
			],
			"oracle_text": "Double strike, reach, trample\nWard {2}\n{1}{R}{G}, Exile Wilson, Ardent Bear from your graveyard: Target creature you control perpetually gains double strike. Activate only as a sorcery.",
			"power": "2",
			"toughness": "3"
		},
		{
			"id": "f5c5c11f-1d9e-48ba-be8b-b518aec31280",
			"oracle_id": "d9fdfc38-ef02-4f36-8ad4-6432f2bd7253",
			"name": "Wilson, Urbane Bear",
			"layout": "normal",
			"type_line": "Legendary Creature — Bear Warrior",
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
				"Lifelink",
				"Reach",
				"Trample",
				"Ward"
			],
			"oracle_text": "Reach, trample, lifelink\nWard {2}\n{1}{G}{W}, Exile Wilson, Urbane Bear from your graveyard: Target creature you control perpetually gains lifelink. Activate only as a sorcery.",
			"power": "3",
			"toughness": "4"
		}
	]`
