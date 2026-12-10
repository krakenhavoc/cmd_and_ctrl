package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Viconia, Nightsinger's Disciple — Legendary Creature — Elf Cleric {1}{B},
// 2/3 (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060, seam S8-34,
// #6479):
//
//	"Specialize {2}
//	 {1}: Exile target card from a graveyard."
//
// Specialize is S7-07; the five Disciples (Rebirth, Arcana, Blood,
// Violence, Strength) are filed below from the dump's own records, per the
// Q16 definitions file (specialize). The exile is linked to the creature,
// which each Disciple reads as "cards exiled with this creature".
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bfd05128-6a04-49e9-8744-e044099358e3",
		Name:         "Viconia, Nightsinger's Disciple",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{2}"), effects.ViconiaExileFromAGraveyard()},
	})
	effects.RegisterSpecializeFamily("bfd05128-6a04-49e9-8744-e044099358e3", viconiaNightsingersDiscipleForms, map[string]string{
		"W": "Viconia, Disciple of Rebirth",
		"U": "Viconia, Disciple of Arcana",
		"B": "Viconia, Disciple of Blood",
		"R": "Viconia, Disciple of Violence",
		"G": "Viconia, Disciple of Strength",
	})
}

// viconiaNightsingersDiscipleForms are the five Disciples as the dump prints them (TestSpecializeFamiliesMatchTheDump).
const viconiaNightsingersDiscipleForms = `[
		{
			"id": "09e86aad-5f99-404b-b66f-39e791c3a53f",
			"oracle_id": "d402cfff-6245-436c-b39b-61cb62c17e4f",
			"name": "Viconia, Disciple of Rebirth",
			"layout": "normal",
			"type_line": "Legendary Creature — Elf Cleric",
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
				"Conjure"
			],
			"oracle_text": "When this creature specializes, conjure a duplicate of target creature card exiled with this creature into your hand. The duplicate perpetually gains prismatic. If it has mana value 3 or less, you may put it onto the battlefield.\n{1}: Exile target card from a graveyard.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "5a453d3e-3329-4d11-985e-83ec48065fa1",
			"oracle_id": "91fffc09-cb01-4705-afff-84a462e99e9e",
			"name": "Viconia, Disciple of Arcana",
			"layout": "normal",
			"type_line": "Legendary Creature — Elf Cleric",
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
				"Conjure"
			],
			"oracle_text": "When this creature specializes, choose up to one target creature card and up to one target instant or sorcery card from among cards exiled with this creature. Conjure a duplicate of each of those cards into your hand. The duplicates perpetually gain prismatic.\n{1}: Exile target card from a graveyard.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "a4731154-ca3c-4bd9-8698-44284b3426e3",
			"oracle_id": "d2b20eb8-b80d-4dd4-ae2a-9d5b3838e3e1",
			"name": "Viconia, Disciple of Blood",
			"layout": "normal",
			"type_line": "Legendary Creature — Elf Cleric",
			"mana_cost": "{1}{B}{B}",
			"cmc": 3.0,
			"colors": [
				"B"
			],
			"color_identity": [
				"B"
			],
			"keywords": [
				"Conjure"
			],
			"oracle_text": "When this creature specializes, conjure a duplicate of target creature card exiled with this creature into your hand. The duplicate perpetually gains prismatic and \"When this creature enters, each opponent loses 2 life and you gain 2 life.\"\n{1}: Exile target card from a graveyard.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "106227c3-2226-4be7-9fc6-59d676c677e8",
			"oracle_id": "c81aef10-a012-4e8a-9490-1686faeacb20",
			"name": "Viconia, Disciple of Violence",
			"layout": "normal",
			"type_line": "Legendary Creature — Elf Cleric",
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
				"Conjure"
			],
			"oracle_text": "When this creature specializes, conjure a duplicate of target creature card exiled with this creature into your hand. The duplicate perpetually gets +1/+0 and gains haste and prismatic.\n{1}: Exile target card from a graveyard.",
			"power": "3",
			"toughness": "4"
		},
		{
			"id": "88d1871c-5cc8-4ab6-8284-e884cc56554d",
			"oracle_id": "ca9701f0-20c0-409c-9cb0-5872c8549af4",
			"name": "Viconia, Disciple of Strength",
			"layout": "normal",
			"type_line": "Legendary Creature — Elf Cleric",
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
				"Conjure"
			],
			"oracle_text": "When this creature specializes, conjure a duplicate of target creature card exiled with this creature into your hand. The duplicate perpetually gets +2/+2 and gains prismatic.\n{1}: Exile target card from a graveyard.",
			"power": "3",
			"toughness": "4"
		}
	]`
