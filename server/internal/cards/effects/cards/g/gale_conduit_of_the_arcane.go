package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gale, Conduit of the Arcane — Legendary Creature — Human Wizard {3}{U}, 2/3
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Specialize {2}
//	 When Gale, Conduit of the Arcane enters, if you cast it, return target
//	 instant or sorcery card from your graveyard to your hand."
//
// Annie Flash's "if you cast it" read of the entering permanent's cast
// provenance (CR 603.4) over a graveyard target, returned to hand. The five
// specialized Gales are filed below from the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a12887b3-7932-40a4-8bae-0bf3fb32e117",
		Name:         "Gale, Conduit of the Arcane",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{2}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventETB, effects.AllOf(effects.Self, effects.GeologicalAppraiserWasCast),
					"Gale, Conduit of the Arcane — return target instant or sorcery card from your graveyard to your hand",
					effects.ReturnFirstLegalGraveyardTargetToHand),
				effects.TargetCardInGraveyard("target instant or sorcery card from your graveyard",
					effects.YouOwn(), effects.Or(effects.Instant(), effects.Sorcery()))),
		},
	})
	effects.RegisterSpecializeFamily("a12887b3-7932-40a4-8bae-0bf3fb32e117", galeConduitOfTheArcaneForms, map[string]string{
		"W": "Gale, Holy Conduit",
		"U": "Gale, Temporal Conduit",
		"B": "Gale, Abyssal Conduit",
		"R": "Gale, Storm Conduit",
		"G": "Gale, Primeval Conduit",
	})
}

// galeConduitOfTheArcaneForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const galeConduitOfTheArcaneForms = `[
		{
			"id": "5325ea46-0323-4aef-9b5b-791da2d6f28a",
			"oracle_id": "01a83bd6-8c4f-4025-8f78-f5c4837c1a22",
			"name": "Gale, Primeval Conduit",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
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
			"oracle_text": "Whenever you cast an instant or sorcery spell, put two +1/+1 counters on target creature.",
			"power": "4",
			"toughness": "5"
		},
		{
			"id": "4ce7df96-096c-4ee1-9a0c-1972c26e7be7",
			"oracle_id": "1c3105d2-21cf-47f1-a615-bb7a0d5e3d8d",
			"name": "Gale, Abyssal Conduit",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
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
			"oracle_text": "Whenever you cast an instant or sorcery spell, each opponent loses 2 life.",
			"power": "4",
			"toughness": "5"
		},
		{
			"id": "c15ce9e3-133d-4001-9687-d699a3333f28",
			"oracle_id": "2807f9a9-34c2-4036-b726-312d2254ee7b",
			"name": "Gale, Temporal Conduit",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
			"mana_cost": "{3}{U}{U}",
			"cmc": 5.0,
			"colors": [
				"U"
			],
			"color_identity": [
				"U"
			],
			"oracle_text": "Whenever you cast an instant or sorcery spell, draw a card, then discard a card.",
			"power": "4",
			"toughness": "5"
		},
		{
			"id": "ce2f7090-10a9-401a-a125-c7fb805b518c",
			"oracle_id": "8f788db4-21a0-4bb2-a162-bb4efe8e4a13",
			"name": "Gale, Holy Conduit",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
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
			"oracle_text": "Whenever you cast an instant or sorcery spell, create a 1/1 white Pegasus creature token with flying.",
			"power": "4",
			"toughness": "5"
		},
		{
			"id": "a5af138b-5ca3-4427-b58d-e701b6894752",
			"oracle_id": "e4fa7661-d027-43fa-b8f7-41853306dea1",
			"name": "Gale, Storm Conduit",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Wizard",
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
			"oracle_text": "Whenever you cast an instant or sorcery spell, Gale, Storm Conduit perpetually gains \"Creatures you control get +1/+0.\"",
			"power": "4",
			"toughness": "5"
		}
	]`
