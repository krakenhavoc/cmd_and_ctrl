package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lulu, Forgetful Hollyphant — Legendary Creature — Elephant Angel {2}{W}, 1/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Flying
//	 Specialize {2}
//	 When Lulu, Forgetful Hollyphant enters, you get a one-time boon with
//	 "When you cast a creature spell without flying, it perpetually gains
//	 flying.""
//
// The boon is an EmblemSpec{Boon: true} with one trigger (Jaheira, Stirring
// Harper's shape): it triggers once, on the next creature spell without flying
// (read through the spell's layered view), and the card perpetually gains flying
// (S7-04) only while it is still that spell (CR 400.7). The five specialized
// Lulus are filed below from the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "93f87009-58ab-4a7a-a7d6-0b8fdf4cdf49",
		Name:            "Lulu, Forgetful Hollyphant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated:       []effects.ActivatedAbility{effects.Specialize("{2}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Lulu, Forgetful Hollyphant — you get a one-time boon",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateEmblem{}.Apply(effects.NewContext(g, item))
				}),
		},
		Emblem: &effects.EmblemSpec{
			Label: "Lulu, Forgetful Hollyphant boon",
			Text:  "When you cast a creature spell without flying, it perpetually gains flying.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.Gap8BoonCreatureSpellWithoutFlyingGainsFlying("Lulu, Forgetful Hollyphant boon — that creature perpetually gains flying"),
			},
		},
	})
	effects.RegisterSpecializeFamily("93f87009-58ab-4a7a-a7d6-0b8fdf4cdf49", luluForgetfulHollyphantForms, map[string]string{
		"W": "Lulu, Helpful Hollyphant",
		"U": "Lulu, Curious Hollyphant",
		"B": "Lulu, Vengeful Hollyphant",
		"R": "Lulu, Inspiring Hollyphant",
		"G": "Lulu, Wild Hollyphant",
	})
}

// luluForgetfulHollyphantForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const luluForgetfulHollyphantForms = `[
		{
			"id": "b7bc9dde-489f-4406-bd17-a11173af8b78",
			"oracle_id": "34524530-250e-4fab-b363-d2176d0061e0",
			"name": "Lulu, Curious Hollyphant",
			"layout": "normal",
			"type_line": "Legendary Creature — Elephant Angel",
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
			"keywords": [
				"Flying"
			],
			"oracle_text": "Flying\nWhenever you attack with one or more other creatures with flying, draw that many cards, then discard a card.",
			"power": "2",
			"toughness": "4"
		},
		{
			"id": "220484e0-29fb-4f7a-abf1-a22381ac5d3b",
			"oracle_id": "3695c512-3dc3-4a3d-8eae-33914c0c79db",
			"name": "Lulu, Inspiring Hollyphant",
			"layout": "normal",
			"type_line": "Legendary Creature — Elephant Angel",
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
			"keywords": [
				"Flying"
			],
			"oracle_text": "Flying\nWhenever you attack with one or more other creatures with flying, create that many 1/1 white Soldier creature tokens that are tapped and attacking.",
			"power": "2",
			"toughness": "4"
		},
		{
			"id": "dfeb2ffb-8690-45b9-a1cf-5dc00534cbea",
			"oracle_id": "49f6e521-0624-4906-b88d-8a52d625e541",
			"name": "Lulu, Helpful Hollyphant",
			"layout": "normal",
			"type_line": "Legendary Creature — Elephant Angel",
			"mana_cost": "{2}{W}{W}",
			"cmc": 4.0,
			"colors": [
				"W"
			],
			"color_identity": [
				"W"
			],
			"keywords": [
				"Flying"
			],
			"oracle_text": "Flying\nWhenever you attack with one or more other creatures with flying, you gain twice that much life.",
			"power": "2",
			"toughness": "4"
		},
		{
			"id": "3f025777-5aff-4b2f-ada2-bfe2c0ce0a35",
			"oracle_id": "756c1004-e935-4e30-a40a-e74de379143f",
			"name": "Lulu, Wild Hollyphant",
			"layout": "normal",
			"type_line": "Legendary Creature — Elephant Angel",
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
				"Flying"
			],
			"oracle_text": "Flying\nWhenever you attack with one or more other creatures with flying, those creatures get +2/+2 until end of turn.",
			"power": "2",
			"toughness": "4"
		},
		{
			"id": "abe0e5d1-efd5-4b1e-b0d1-3279c5b07c1d",
			"oracle_id": "f8e6c53b-6de1-4747-8e32-0bb273b12141",
			"name": "Lulu, Vengeful Hollyphant",
			"layout": "normal",
			"type_line": "Legendary Creature — Elephant Angel",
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
			"keywords": [
				"Flying"
			],
			"oracle_text": "Flying\nWhenever you attack with one or more other creatures with flying, each opponent loses that much life and you gain that much life.",
			"power": "2",
			"toughness": "4"
		}
	]`
