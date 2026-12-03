package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vhal, Eager Scholar — Legendary Creature — Human Wizard {2}{U}, 2/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f142, #6479):
//
//	"Specialize {5}
//	 {T}: Draw a card, then discard a card. Put a study counter on Vhal, Eager
//	 Scholar."
//
// Specialize is S7-07 (specialize.go); the five specialized Vhals are filed
// below from the dump's own records. The study counter is put on after the
// loot's prompts are answered, and stays on the card as it specializes, where
// each specialized Vhal removes them.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a308d916-ec99-475c-ba44-0212812daf3f",
		Name:         "Vhal, Eager Scholar",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{5}"), effects.VhalLootAbility(true)},
	})
	effects.RegisterSpecializeFamily("a308d916-ec99-475c-ba44-0212812daf3f", vhalEagerScholarForms, map[string]string{
		"G": "Vhal, Scholar of Creation",
		"W": "Vhal, Scholar of Tactics",
		"R": "Vhal, Scholar of Elements",
		"B": "Vhal, Scholar of Mortality",
		"U": "Vhal, Scholar of Prophecy",
	})
}

// vhalEagerScholarForms are the five specialized Vhals as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const vhalEagerScholarForms = `[
		{
			"id": "c1c5f151-205e-4adc-a18c-37387cf2e26e",
			"oracle_id": "189a8465-ad45-43fc-a65e-728930a48524",
			"name": "Vhal, Scholar of Creation",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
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
			"keywords": [
				"Seek"
			],
			"oracle_text": "When this creature specializes, remove all study counters from it. Seek two creature cards with mana value less than or equal to the number of study counters removed this way. Put one of them onto the battlefield and shuffle the other into your library.\n{T}: Draw a card, then discard a card.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "ceda0f03-eb50-4a4a-98a2-854ee9ab74ed",
			"oracle_id": "29732de3-d41d-493a-9bad-6d38e8b6ea3f",
			"name": "Vhal, Scholar of Tactics",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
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
			"oracle_text": "When this creature specializes, remove all study counters from it. When you do, distribute that many +1/+1 counters among any number of target creatures.\n{T}: Draw a card, then discard a card.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "df6b9c9e-94cf-45db-98a8-940e85117c2a",
			"oracle_id": "817dda5d-acfd-47f6-ba57-b41b17db4821",
			"name": "Vhal, Scholar of Elements",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
			"mana_cost": "{2}{U}{R}",
			"cmc": 4.0,
			"colors": [
				"R",
				"U"
			],
			"color_identity": [
				"R",
				"U"
			],
			"oracle_text": "When this creature specializes, remove all study counters from it. When you do, Vhal, Scholar of Elements deals that much damage to target creature or planeswalker an opponent controls.\n{T}: Draw a card, then discard a card.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "2e9d1559-d4c5-4159-8728-08d7c3ea1297",
			"oracle_id": "9e936885-0786-41b5-933a-d0953e751116",
			"name": "Vhal, Scholar of Mortality",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
			"mana_cost": "{2}{U}{B}",
			"cmc": 4.0,
			"colors": [
				"B",
				"U"
			],
			"color_identity": [
				"B",
				"U"
			],
			"oracle_text": "When this creature specializes, remove all study counters from it. When you do, put target creature card with mana value less than or equal to the number of study counters removed this way from a graveyard onto the battlefield under your control.\n{T}: Draw a card, then discard a card.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "38e3a033-f512-47ab-8965-7c2f3bdb302b",
			"oracle_id": "f84bcd39-243d-4531-8320-48d6258d8833",
			"name": "Vhal, Scholar of Prophecy",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
			"mana_cost": "{2}{U}{U}",
			"cmc": 4.0,
			"colors": [
				"U"
			],
			"color_identity": [
				"U"
			],
			"oracle_text": "When this creature specializes, remove all study counters from it. Look at that many cards from the top of your library. Put one of those cards into your hand and the rest on the bottom of your library in a random order.\n{T}: Draw a card, then discard a card.",
			"power": "4",
			"toughness": "4"
		}
	]`
