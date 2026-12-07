package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alora, Rogue Companion — Legendary Creature — Halfling Rogue {3}{U}, 3/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Specialize {2}
//	 Whenever you attack, up to one target attacking creature can't be blocked
//	 this turn. At the beginning of the next end step, return that creature to
//	 its owner's hand."
//
// Alora, Merry Thief's attack trigger (Gap7AttackingCreatureTrigger) with the
// plain return as its delayed body, and Specialize (S7-07). The five
// specialized Aloras are filed below from the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "85e2a2e7-2627-4634-a003-443268e000b3",
		Name:         "Alora, Rogue Companion",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{2}")},
		Triggered: []game.TriggeredAbility{
			effects.Gap7AttackingCreatureTrigger("Alora, Rogue Companion",
				"Alora, Rogue Companion — up to one target attacking creature can't be blocked this turn; return it to its owner's hand at the beginning of the next end step",
				effects.S82GapB221ReturnListedToHandBody),
		},
	})
	effects.RegisterSpecializeFamily("85e2a2e7-2627-4634-a003-443268e000b3", aloraRogueCompanionForms, map[string]string{
		"W": "Alora, Cheerful Mastermind",
		"U": "Alora, Cheerful Thief",
		"B": "Alora, Cheerful Assassin",
		"R": "Alora, Cheerful Swashbuckler",
		"G": "Alora, Cheerful Scout",
	})
}

// aloraRogueCompanionForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const aloraRogueCompanionForms = `[
		{
			"id": "a9167bcc-e0cd-4320-911f-3fa33fd561da",
			"oracle_id": "3953cf2b-f6b6-482f-b730-05185b40eab4",
			"name": "Alora, Cheerful Swashbuckler",
			"layout": "normal",
			"type_line": "Legendary Creature — Halfling Rogue",
			"mana_cost": "{3}{U}{R}",
			"cmc": 5.0,
			"colors": [
				"R",
				"U"
			],
			"color_identity": [
				"R",
				"U"
			],
			"keywords": [
				"Treasure"
			],
			"oracle_text": "Whenever you attack, up to one target attacking creature can't be blocked this turn. At the beginning of the next end step, return that creature to its owner's hand. If you do, create a Treasure token.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "f7057698-98bc-4eff-822c-7a0fc6e91036",
			"oracle_id": "73a2ed6f-6506-4287-9eb0-62269f5b2166",
			"name": "Alora, Cheerful Scout",
			"layout": "normal",
			"type_line": "Legendary Creature — Halfling Rogue Scout",
			"mana_cost": "{3}{G}{U}",
			"cmc": 5.0,
			"colors": [
				"G",
				"U"
			],
			"color_identity": [
				"G",
				"U"
			],
			"oracle_text": "Whenever you attack, up to one target attacking creature can't be blocked this turn. At the beginning of the next end step, return that creature to its owner's hand. If you do, it perpetually gets +1/+1.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "f7b9912d-f21d-4442-8878-16743fbc0fc0",
			"oracle_id": "7a13bf71-8b48-4e29-993e-5c117782d3f1",
			"name": "Alora, Cheerful Assassin",
			"layout": "normal",
			"type_line": "Legendary Creature — Halfling Rogue Assassin",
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
			"oracle_text": "Whenever you attack, up to one target attacking creature can't be blocked this turn. At the beginning of the next end step, return that creature to its owner's hand. If you do, each opponent loses 2 life.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "96a934fb-3a10-4d1c-984a-02df58e0fb2a",
			"oracle_id": "b5c21cb0-95fc-4056-9c69-d1eba3bc853b",
			"name": "Alora, Cheerful Mastermind",
			"layout": "normal",
			"type_line": "Legendary Creature — Halfling Rogue",
			"mana_cost": "{3}{W}{U}",
			"cmc": 5.0,
			"colors": [
				"U",
				"W"
			],
			"color_identity": [
				"U",
				"W"
			],
			"oracle_text": "Whenever you attack, up to one target attacking creature can't be blocked this turn. At the beginning of the next end step, return that creature to its owner's hand. If you do, create a 1/1 white Soldier creature token.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "e01b93ba-77f2-44d8-8eea-00b39c1fd7f9",
			"oracle_id": "e53b46ab-3705-4f77-8477-b9f90d34526f",
			"name": "Alora, Cheerful Thief",
			"layout": "normal",
			"type_line": "Legendary Creature — Halfling Rogue",
			"mana_cost": "{3}{U}{U}",
			"cmc": 5.0,
			"colors": [
				"U"
			],
			"color_identity": [
				"U"
			],
			"oracle_text": "Whenever you attack, up to one target attacking creature can't be blocked this turn. At the beginning of the next end step, return that creature to its owner's hand. If you do, a creature of your choice an opponent controls perpetually gets -1/-0.",
			"power": "4",
			"toughness": "4"
		}
	]`
