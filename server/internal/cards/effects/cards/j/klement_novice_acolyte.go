package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Klement, Novice Acolyte — Legendary Creature — Tiefling Cleric {1}{W}, 2/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Specialize {2}
//	 When Klement, Novice Acolyte enters, creature cards in your hand
//	 perpetually get +1/+1."
//
// Begin Anew's second sentence (Gap7F125CreatureCardsInHandGrow, S7-04): every
// creature card in the controller's hand as the trigger resolves gets a
// perpetual +1/+1 that follows it through every zone. The five specialized
// Klements are filed below from the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0432a120-be1b-496b-b8cd-36f757e09425",
		Name:         "Klement, Novice Acolyte",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{2}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Klement, Novice Acolyte — creature cards in your hand perpetually get +1/+1",
				func(g *game.Game, item *game.StackItem) error {
					return effects.Gap7F125CreatureCardsInHandGrow(effects.NewContext(g, item), 1, 1)
				}),
		},
	})
	effects.RegisterSpecializeFamily("0432a120-be1b-496b-b8cd-36f757e09425", klementNoviceAcolyteForms, map[string]string{
		"W": "Klement, Life Acolyte",
		"U": "Klement, Knowledge Acolyte",
		"B": "Klement, Death Acolyte",
		"R": "Klement, Tempest Acolyte",
		"G": "Klement, Nature Acolyte",
	})
}

// klementNoviceAcolyteForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const klementNoviceAcolyteForms = `[
		{
			"id": "647a26b0-931c-4751-8bd1-1da6a18f42f0",
			"oracle_id": "2d22d905-2f30-426c-b610-e5579141da10",
			"name": "Klement, Life Acolyte",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Cleric",
			"mana_cost": "{1}{W}{W}",
			"cmc": 3.0,
			"colors": [
				"W"
			],
			"color_identity": [
				"W"
			],
			"keywords": [
				"Lifelink"
			],
			"oracle_text": "Lifelink\nWhen this creature specializes, you get a one-time boon with \"When you cast a creature spell, that creature enters with a lifelink counter on it.\"",
			"power": "3",
			"toughness": "3"
		},
		{
			"id": "053606f1-9abd-4b74-a858-d702afcc491d",
			"oracle_id": "3aa9bae0-7cc6-4002-beef-184772f99fb4",
			"name": "Klement, Knowledge Acolyte",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Cleric",
			"mana_cost": "{1}{W}{U}",
			"cmc": 3.0,
			"colors": [
				"U",
				"W"
			],
			"color_identity": [
				"U",
				"W"
			],
			"keywords": [
				"Seek",
				"Vigilance"
			],
			"oracle_text": "Vigilance\nWhen this creature specializes, seek three nonland permanent cards. Choose one of those cards and shuffle the rest into your library.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "b2e5dab8-3a04-4c14-815a-df2de7e81a57",
			"oracle_id": "7108939e-521f-4a1a-b148-d83e38708a6a",
			"name": "Klement, Tempest Acolyte",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Cleric",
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
				"Double strike"
			],
			"oracle_text": "Double strike\nWhenever Klement, Tempest Acolyte is dealt damage, it deals that much damage to any target.",
			"power": "2",
			"toughness": "3"
		},
		{
			"id": "783a7e1a-2ff2-4c0f-bfcc-f08ffcb07f0f",
			"oracle_id": "dd1960ae-7e67-42aa-a2eb-59205126aa11",
			"name": "Klement, Nature Acolyte",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Cleric",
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
			"oracle_text": "When Klement, Nature Acolyte leaves the battlefield, create a 4/4 green Ox creature token.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "9122efb8-c9f2-46e3-8cb0-2917a60c99d3",
			"oracle_id": "efee1083-77c9-4c55-9676-b2f2a6507c1f",
			"name": "Klement, Death Acolyte",
			"layout": "normal",
			"type_line": "Legendary Creature — Tiefling Cleric",
			"mana_cost": "{1}{W}{B}",
			"cmc": 3.0,
			"colors": [
				"B",
				"W"
			],
			"color_identity": [
				"B",
				"W"
			],
			"oracle_text": "When this creature specializes, create two 2/2 black Zombie creature tokens.",
			"power": "3",
			"toughness": "3"
		}
	]`
