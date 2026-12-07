package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sarevok the Usurper — Legendary Creature — Human Knight {3}{B}, 3/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Specialize {3}
//	 At the beginning of combat on your turn, target creature you control gets
//	 +X/+0 until end of turn, where X is the number of creature cards in your
//	 graveyard."
//
// The Usurpers' combat trigger (SarevokPump) counting creature cards only. The
// five specialized Sarevoks are filed below from the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e1a06ac0-cb7f-41e6-b035-361b7a7ef560",
		Name:         "Sarevok the Usurper",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{3}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtBeginningOfYourCombat("Sarevok the Usurper — target creature you control gets +X/+0 until end of turn (X = creature cards in your graveyard)",
				effects.SarevokPump("Sarevok the Usurper — target creature you control gets +X/+0 until end of turn (X = creature cards in your graveyard)", "", "creature")),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
	effects.RegisterSpecializeFamily("e1a06ac0-cb7f-41e6-b035-361b7a7ef560", sarevokTheUsurperForms, map[string]string{
		"W": "Sarevok, Divine Usurper",
		"U": "Sarevok, Deceitful Usurper",
		"B": "Sarevok, Deadly Usurper",
		"R": "Sarevok, Ferocious Usurper",
		"G": "Sarevok, Mighty Usurper",
	})
}

// sarevokTheUsurperForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const sarevokTheUsurperForms = `[
		{
			"id": "fc3c6c19-b384-4b37-9846-32a654e9bbdb",
			"oracle_id": "558584a2-69eb-4cb9-b8a5-479a61214b40",
			"name": "Sarevok, Deceitful Usurper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Knight",
			"mana_cost": "{3}{U}{B}",
			"cmc": 5.0,
			"colors": [
				"B",
				"U"
			],
			"color_identity": [
				"B",
				"U"
			],
			"oracle_text": "At the beginning of combat on your turn, target creature you control gets +X/+0 until end of turn, where X is the number of creature, instant, and sorcery cards in your graveyard.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "682967a2-0f16-460c-8ad8-cb79bf500e23",
			"oracle_id": "62aedf66-1fac-450c-a05e-01015543458e",
			"name": "Sarevok, Ferocious Usurper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Knight",
			"mana_cost": "{3}{B}{R}",
			"cmc": 5.0,
			"colors": [
				"B",
				"R"
			],
			"color_identity": [
				"B",
				"R"
			],
			"keywords": [
				"Menace"
			],
			"oracle_text": "Menace\nAt the beginning of combat on your turn, target creature you control gains menace and gets +X/+0 until end of turn, where X is the number of creature cards in your graveyard.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "53989d3d-ebde-41b3-ac83-013bfa5fb50e",
			"oracle_id": "87457642-5036-48c6-9806-68a053cc8e57",
			"name": "Sarevok, Deadly Usurper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Knight",
			"mana_cost": "{3}{B}{B}",
			"cmc": 5.0,
			"colors": [
				"B"
			],
			"color_identity": [
				"B"
			],
			"keywords": [
				"Seek",
				"Conjure"
			],
			"oracle_text": "When this creature specializes, seek a creature card and put it into your graveyard, then conjure two duplicates of it into your graveyard.\nAt the beginning of combat on your turn, target creature you control gets +X/+0 until end of turn, where X is the number of creature cards in your graveyard.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "3d687863-5e33-4401-9da2-d573ada490aa",
			"oracle_id": "aeb9376f-aa8a-4ac4-ac44-3c78ba53da36",
			"name": "Sarevok, Divine Usurper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Knight",
			"mana_cost": "{3}{W}{B}",
			"cmc": 5.0,
			"colors": [
				"B",
				"W"
			],
			"color_identity": [
				"B",
				"W"
			],
			"keywords": [
				"First strike"
			],
			"oracle_text": "First strike\nAt the beginning of combat on your turn, target creature you control gains first strike and gets +X/+0 until end of turn, where X is the number of creature cards in your graveyard.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "be03bbfb-daa4-4213-8a9c-31253abf7d15",
			"oracle_id": "ba2fdfb6-0a8b-440f-9582-1fa689f96720",
			"name": "Sarevok, Mighty Usurper",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Knight",
			"mana_cost": "{3}{B}{G}",
			"cmc": 5.0,
			"colors": [
				"B",
				"G"
			],
			"color_identity": [
				"B",
				"G"
			],
			"keywords": [
				"Trample"
			],
			"oracle_text": "Trample\nAt the beginning of combat on your turn, target creature you control gains trample and gets +X/+0 until end of turn, where X is the number of creature cards in your graveyard.",
			"power": "4",
			"toughness": "4"
		}
	]`
