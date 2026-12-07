package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shadowheart, Sharran Cleric — Legendary Creature — Human Elf Cleric {1}{B}, 2/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP8 g002, #6479):
//
//	"Deathtouch
//	 Specialize {2}. Activate only if a player has 13 or less life.
//	 At the beginning of your end step, Shadowheart, Sharran Cleric deals 1
//	 damage to each player."
//
// The specialized Shadowhearts' end-step clause (OldF089ShadowheartEndStep: one
// damage event to each player in turn order, the controller included, CR 120.3),
// and Specialize with its "activate only if" read as the Duskmourn taplands read
// "a player has 13 or less life" (APlayerHasLifeAtMost), checked when the
// ability is activated. The five specialized Shadowhearts are filed below from
// the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f60d6c0c-17c2-4823-8f2a-a3ac644caa14",
		Name:            "Shadowheart, Sharran Cleric",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Activated:       []effects.ActivatedAbility{shadowheartSharranSpecialize()},
		Triggered: []game.TriggeredAbility{
			effects.OldF089ShadowheartEndStep("Shadowheart, Sharran Cleric"),
		},
	})
	effects.RegisterSpecializeFamily("f60d6c0c-17c2-4823-8f2a-a3ac644caa14", shadowheartSharranClericForms, map[string]string{
		"W": "Shadowheart, Cleric of Order",
		"U": "Shadowheart, Cleric of Trickery",
		"B": "Shadowheart, Cleric of Graves",
		"R": "Shadowheart, Cleric of War",
		"G": "Shadowheart, Cleric of Twilight",
	})
}

// shadowheartSharranSpecialize is Specialize {2} with "Activate only if a
// player has 13 or less life."
func shadowheartSharranSpecialize() effects.ActivatedAbility {
	ab := effects.Specialize("{2}")
	ab.Condition = func(g *game.Game, controller, _ uuid.UUID) bool {
		return effects.APlayerHasLifeAtMost(13)(g, controller)
	}
	return ab
}

// shadowheartSharranClericForms are the five specialized cards as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const shadowheartSharranClericForms = `[
		{
			"id": "aaa5398c-bf87-4788-8901-23fd3f03fa80",
			"oracle_id": "622ac20e-593a-4ef5-80b1-e717ba431b5a",
			"name": "Shadowheart, Cleric of Twilight",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Cleric",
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
				"Deathtouch"
			],
			"oracle_text": "Deathtouch\nShadowheart, Cleric of Twilight can't be blocked by creatures with power 2 or less.\nAt the beginning of your end step, Shadowheart deals 1 damage to each player.\nWhenever you lose life during your turn, put a +1/+1 counter on Shadowheart.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "0f312f26-3715-4a5d-874a-2ccfd3346027",
			"oracle_id": "7e124d4d-ca0c-4c26-b3b4-8b3665dd0a5b",
			"name": "Shadowheart, Cleric of War",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Cleric",
			"mana_cost": "{1}{B}{R}",
			"cmc": 3.0,
			"colors": [
				"B",
				"R"
			],
			"color_identity": [
				"B",
				"R"
			],
			"keywords": [
				"Deathtouch"
			],
			"oracle_text": "Deathtouch\nAt the beginning of your end step, Shadowheart, Cleric of War deals 1 damage to each player.\nWhenever you lose life during your turn, Shadowheart deals that much damage to each opponent.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "41221cb3-5cb8-4f34-9f2b-3adff592e052",
			"oracle_id": "ab2eb85c-a7ed-407e-b1b1-210735f8897c",
			"name": "Shadowheart, Cleric of Order",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Cleric",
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
			"keywords": [
				"Deathtouch"
			],
			"oracle_text": "Deathtouch\nAt the beginning of your end step, Shadowheart, Cleric of Order deals 1 damage to each player.\nWhenever you lose life during your turn, create a 2/2 white Knight creature token.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "8426b3ef-ece4-43bc-b341-c2b1eb260aaa",
			"oracle_id": "d92b853b-433b-4c76-9d39-d6796be8adda",
			"name": "Shadowheart, Cleric of Trickery",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Cleric",
			"mana_cost": "{1}{U}{B}",
			"cmc": 3.0,
			"colors": [
				"B",
				"U"
			],
			"color_identity": [
				"B",
				"U"
			],
			"keywords": [
				"Deathtouch"
			],
			"oracle_text": "Deathtouch\nAt the beginning of your end step, Shadowheart, Cleric of Trickery deals 1 damage to each player.\nWhenever you lose life during your turn, draw a card.",
			"power": "4",
			"toughness": "4"
		},
		{
			"id": "5e9f4bd3-cd02-45bd-baa3-c8eb4eea73fb",
			"oracle_id": "ed8336af-86e7-4261-bcae-795b0434a450",
			"name": "Shadowheart, Cleric of Graves",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Elf Cleric",
			"mana_cost": "{1}{B}{B}",
			"cmc": 3.0,
			"colors": [
				"B"
			],
			"color_identity": [
				"B"
			],
			"keywords": [
				"Lifelink",
				"Deathtouch"
			],
			"oracle_text": "Deathtouch, lifelink\nAt the beginning of your end step, Shadowheart, Cleric of Graves deals 1 damage to each player.",
			"power": "4",
			"toughness": "4"
		}
	]`
