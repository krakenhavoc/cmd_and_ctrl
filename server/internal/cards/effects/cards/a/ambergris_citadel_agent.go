package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ambergris, Citadel Agent — Legendary Creature — Dwarf Cleric {2}{R}, 3/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g001, #6479):
//
//	"Haste
//	 Specialize {3}
//	 Whenever Ambergris, Citadel Agent attacks, you may discard your hand and
//	 draw two cards."
//
// Ambergris, Agent of Balance's attack trigger without its reflexive clause:
// the "may" is the trigger's own prompt (CR 603.5), and doing it is discarding
// the whole hand and then drawing two. The five specialized Ambergrises are
// filed below from the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "eee56bb2-7b10-48a8-abeb-648fe3d0db8c",
		Name:            "Ambergris, Citadel Agent",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Activated:       []effects.ActivatedAbility{effects.Specialize("{3}")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventAttack, effects.ThisAttacked, "Ambergris, Citadel Agent — you may discard your hand and draw two cards",
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						_, err := effects.DiscardWholeHand(ctx.Game, ctx.Controller())
						return err
					}),
					effects.DrawCards{N: 2},
				)),
				"Ambergris, Citadel Agent — discard your hand and draw two cards?"),
		},
	})
	effects.RegisterSpecializeFamily("eee56bb2-7b10-48a8-abeb-648fe3d0db8c", ambergrisCitadelAgentForms, map[string]string{
		"W": "Ambergris, Agent of Law",
		"U": "Ambergris, Agent of Progress",
		"B": "Ambergris, Agent of Tyranny",
		"R": "Ambergris, Agent of Destruction",
		"G": "Ambergris, Agent of Balance",
	})
}

// ambergrisCitadelAgentForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const ambergrisCitadelAgentForms = `[
		{
			"id": "35c08f45-b0fb-4899-b737-89016bf5f508",
			"oracle_id": "4b242289-b219-4eb1-b5d3-b92453091986",
			"name": "Ambergris, Agent of Tyranny",
			"layout": "normal",
			"type_line": "Legendary Creature — Dwarf Cleric",
			"mana_cost": "{2}{B}{R}",
			"cmc": 4.0,
			"colors": [
				"B",
				"R"
			],
			"color_identity": [
				"B",
				"R"
			],
			"keywords": [
				"Haste"
			],
			"oracle_text": "Haste\nWhenever Ambergris, Agent of Tyranny attacks, you may discard your hand and draw two cards. When you do, target creature an opponent controls gets -X/-X until end of turn, where X is the number of cards you've discarded this turn.",
			"power": "4",
			"toughness": "3"
		},
		{
			"id": "60e885d1-36ac-40b0-86e7-3d6cb8fe73d8",
			"oracle_id": "52f1db63-3954-4f57-b9ea-edb9fc8b207d",
			"name": "Ambergris, Agent of Law",
			"layout": "normal",
			"type_line": "Legendary Creature — Dwarf Cleric",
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
				"Haste"
			],
			"oracle_text": "Haste\nWhenever Ambergris, Agent of Law attacks, you may discard your hand and draw two cards. If you do, other creatures you control get +X/+X until end of turn, where X is the number of cards you've discarded this turn.",
			"power": "4",
			"toughness": "3"
		},
		{
			"id": "36efde69-b544-4fe4-b336-7a4ae66b9ffd",
			"oracle_id": "5e2a076b-3afd-432b-9246-c6a979c2b61d",
			"name": "Ambergris, Agent of Balance",
			"layout": "normal",
			"type_line": "Legendary Creature — Dwarf Cleric",
			"mana_cost": "{2}{R}{G}",
			"cmc": 4.0,
			"colors": [
				"G",
				"R"
			],
			"color_identity": [
				"G",
				"R"
			],
			"keywords": [
				"Haste"
			],
			"oracle_text": "Haste\nWhenever Ambergris, Agent of Balance attacks, you may discard your hand and draw two cards. When you do, put X +1/+1 counters on another target creature you control, where X is the number of cards you've discarded this turn.",
			"power": "4",
			"toughness": "3"
		},
		{
			"id": "d932fe6d-b362-4225-9d75-40f4ae670de7",
			"oracle_id": "e8700eb2-881c-45f7-8ff4-760cfa5edea5",
			"name": "Ambergris, Agent of Destruction",
			"layout": "normal",
			"type_line": "Legendary Creature — Dwarf Cleric",
			"mana_cost": "{2}{R}{R}",
			"cmc": 4.0,
			"colors": [
				"R"
			],
			"color_identity": [
				"R"
			],
			"keywords": [
				"Haste"
			],
			"oracle_text": "Haste\nWhenever Ambergris, Agent of Destruction attacks, you may discard your hand and draw two cards. If you do, Ambergris deals X damage to each opponent, where X is the number of cards you've discarded this turn.",
			"power": "4",
			"toughness": "3"
		},
		{
			"id": "79a37d51-bfd4-44a0-8a71-8a641ce384c6",
			"oracle_id": "f1bcc02f-c57e-4472-b3fa-9869a0a3e9f1",
			"name": "Ambergris, Agent of Progress",
			"layout": "normal",
			"type_line": "Legendary Creature — Dwarf Cleric",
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
			"keywords": [
				"Haste"
			],
			"oracle_text": "Haste\nWhenever Ambergris, Agent of Progress attacks, you may discard your hand and draw three cards.",
			"power": "4",
			"toughness": "3"
		}
	]`
