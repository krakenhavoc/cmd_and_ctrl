package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imoen, Trickster Friend — Legendary Creature — Human Rogue Wizard {1}{U},
// 2/1 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f138, #6479):
//
//	"Specialize {5}. This ability costs {3} less to activate if there are
//	 two or more instant and/or sorcery cards in your graveyard.
//	 Imoen, Trickster Friend can't be blocked as long as it's attacking
//	 alone."
//
// Specialize is S7-07 (specialize.go) with the ability's own cost clause
// (CR 601.2f via 602.2b); the five specialized Imoens are filed below from
// the dump's own records.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9e530354-2876-4669-a5d8-14a33da0e364",
		Name:         "Imoen, Trickster Friend",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.ImoenSpecialize()},
		BlockRules:   []game.BlockRule{effects.CantBeBlockedWhile(effects.OnSelf(), effects.AttackingAlone())},
	})
	effects.RegisterSpecializeFamily("9e530354-2876-4669-a5d8-14a33da0e364", imoenTricksterFriendForms, map[string]string{
		"W": "Imoen, Honorable Trickster",
		"U": "Imoen, Wily Trickster",
		"B": "Imoen, Occult Trickster",
		"R": "Imoen, Chaotic Trickster",
		"G": "Imoen, Wise Trickster",
	})
}

// imoenTricksterFriendForms are the five specialized Imoens as the dump
// prints them (TestSpecializeFamiliesMatchTheDump).
const imoenTricksterFriendForms = `[
		{
			"id": "fa233b9e-d4db-4cda-b540-788263841234",
			"oracle_id": "430271b3-b89d-48aa-8def-6c37e746126f",
			"name": "Imoen, Chaotic Trickster",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Rogue Wizard",
			"mana_cost": "{1}{U}{R}",
			"cmc": 3.0,
			"colors": [
				"R",
				"U"
			],
			"color_identity": [
				"R",
				"U"
			],
			"oracle_text": "Imoen, Chaotic Trickster can't be blocked.\nWhenever Imoen deals combat damage to a player, you may exile an instant or sorcery card from your graveyard. If you do, Imoen deals 2 damage to each opponent.",
			"power": "3",
			"toughness": "2"
		},
		{
			"id": "dfbe16dc-4add-413f-9448-630fad34cad2",
			"oracle_id": "819a5b59-0bc1-4b76-b5fb-41626183218f",
			"name": "Imoen, Honorable Trickster",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Rogue Wizard",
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
			"oracle_text": "Imoen, Honorable Trickster can't be blocked.\nWhenever Imoen deals combat damage to a player, you may exile an instant or sorcery card from your graveyard. If you do, put a +1/+1 counter on each creature you control.",
			"power": "3",
			"toughness": "2"
		},
		{
			"id": "5275f73e-a5ac-48ff-816b-934764dd359e",
			"oracle_id": "38528c64-ede7-4b6e-b55a-5a3342e34c68",
			"name": "Imoen, Occult Trickster",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Rogue Wizard",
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
			"oracle_text": "Imoen, Occult Trickster can't be blocked.\nWhenever Imoen deals combat damage to a player, you may exile an instant or sorcery card from your graveyard. If you do, create a 2/2 black Zombie creature token.",
			"power": "3",
			"toughness": "2"
		},
		{
			"id": "dde0bced-8348-4f65-a18b-ed58ac656599",
			"oracle_id": "a5c74b7b-1a45-475d-b819-41c39b11af31",
			"name": "Imoen, Wily Trickster",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Rogue Wizard",
			"mana_cost": "{1}{U}{U}",
			"cmc": 3.0,
			"colors": [
				"U"
			],
			"color_identity": [
				"U"
			],
			"oracle_text": "Imoen, Wily Trickster can't be blocked.\nWhenever Imoen deals combat damage to a player, you may exile an instant or sorcery card from your graveyard. When you do, tap target creature an opponent controls. That creature doesn't untap during its controller's next untap step.",
			"power": "3",
			"toughness": "2"
		},
		{
			"id": "7a92caf8-557c-4988-b1e2-ff06a05773e1",
			"oracle_id": "42d673ed-8398-4290-b43a-1ef753206c6c",
			"name": "Imoen, Wise Trickster",
			"layout": "normal",
			"type_line": "Legendary Creature — Human Rogue Wizard",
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
			"oracle_text": "Imoen, Wise Trickster can't be blocked.\nWhenever Imoen deals combat damage to a player, you may exile an instant or sorcery card from your graveyard. If you do, draw a card and you may play an additional land this turn.",
			"power": "3",
			"toughness": "2"
		}
	]`
