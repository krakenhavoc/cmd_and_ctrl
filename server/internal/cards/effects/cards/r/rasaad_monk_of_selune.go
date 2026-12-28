package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rasaad, Monk of Selûne — Legendary Creature — Human Monk {2}{W}, 2/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Specialize {5}
//	 When Rasaad, Monk of Selûne enters, exile target creature an opponent
//	 controls until this creature leaves the battlefield."
//
// Banisher Priest's Oblivion Ring tail (CR 610.3). The five specialized
// Rasaads are filed below from the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5285b463-6031-4efb-929e-144e88cd64ac",
		Name:         "Rasaad, Monk of Selûne",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{5}")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Rasaad, Monk of Selûne — exile target creature an opponent controls until this creature leaves the battlefield",
				effects.ExileChosenTargetUntilThisLeaves("Rasaad, Monk of Selûne — the exiled creature returns when Rasaad leaves the battlefield")),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())), game.Purpose{ExilesUntilLeaves: true}),
		},
	})
	effects.RegisterSpecializeFamily("5285b463-6031-4efb-929e-144e88cd64ac", rasaadMonkOfSeluneForms, map[string]string{
		"W": "Rasaad, Radiant Monk",
		"U": "Rasaad, Dragon Monk",
		"B": "Rasaad, Shadow Monk",
		"R": "Rasaad, Warrior Monk",
		"G": "Rasaad, Sylvan Monk",
	})
}

// rasaadMonkOfSeluneForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const rasaadMonkOfSeluneForms = `[
		{
			"id": "154ad44b-0a15-4564-890a-12517d81948f",
			"oracle_id": "367cc766-9380-4f02-b626-cf2224f2ed85",
			"name": "Rasaad, Warrior Monk",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Monk",
			"mana_cost": "{2}{R}{W}",
			"cmc": 4.0,
			"colors": [
				"R",
				"W"
			],
			"color_identity": [
				"R",
				"W"
			],
			"oracle_text": "When Rasaad, Warrior Monk dies, create three 1/1 white Soldier creature tokens.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "96aa9530-5404-4890-8bd0-40b39393afdd",
			"oracle_id": "7541dd66-9e3b-41ae-ad79-ba1b850fed26",
			"name": "Rasaad, Shadow Monk",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Monk",
			"mana_cost": "{2}{W}{B}",
			"cmc": 4.0,
			"colors": [
				"B",
				"W"
			],
			"color_identity": [
				"B",
				"W"
			],
			"oracle_text": "When Rasaad, Shadow Monk dies, create a 4/1 black Skeleton creature token with menace.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "9b544ed7-0df1-4fa0-b62c-d4b4a79bc121",
			"oracle_id": "7ed379b5-a388-45de-ba6c-ea53da42d79c",
			"name": "Rasaad, Dragon Monk",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Monk",
			"mana_cost": "{2}{W}{U}",
			"cmc": 4.0,
			"colors": [
				"U",
				"W"
			],
			"color_identity": [
				"U",
				"W"
			],
			"oracle_text": "When Rasaad, Dragon Monk dies, create two 1/1 blue Faerie Dragon creature tokens with flying.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "e26b4c00-cc85-41a2-8864-4688bef175aa",
			"oracle_id": "9fab24cb-98a4-442b-86cf-d3e75cad77fd",
			"name": "Rasaad, Sylvan Monk",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Monk",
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
			"oracle_text": "When Rasaad, Sylvan Monk dies, create two 2/2 green Boar creature tokens.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "a3698db0-1578-4d22-bd80-beca66e86766",
			"oracle_id": "d58fdb22-4ff3-4cd6-91c8-aaaa76f85071",
			"name": "Rasaad, Radiant Monk",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Monk",
			"mana_cost": "{2}{W}{W}",
			"cmc": 4.0,
			"colors": [
				"W"
			],
			"color_identity": [
				"W"
			],
			"oracle_text": "When this creature specializes, target creature card exiled with this creature perpetually loses all abilities and has base power and toughness 1/1.",
			"power": "4",
			"toughness": "4"
		}
	]`
