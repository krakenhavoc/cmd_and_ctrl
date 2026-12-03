package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gut, Fanatical Priestess — Legendary Creature — Goblin Shaman {4}{R}{R},
// 4/3 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f138, #6479):
//
//	"Specialize {5}
//	 When Gut, Fanatical Priestess enters, up to one target creature you
//	 control fights target creature you don't control. If the creature you
//	 don't control would die this turn, exile it instead."
//
// Specialize is S7-07 (specialize.go): {5}, discard a card, sorcery speed;
// the card perpetually becomes the specialized Gut of the discarded card's
// color, filed below from the dump's own records. The "exile it instead"
// is linked to Gut (CR 607.2a), so the card it exiles is "exiled with this
// creature" for the specialized Guts, which are the same object.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5d65ba1a-3943-4462-9874-62a1afd45bcd",
		Name:         "Gut, Fanatical Priestess",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Specialize("{5}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Gut, Fanatical Priestess — a creature you control fights a creature you don't control", effects.GutPriestessFight),
				effects.Clauses(
					effects.UpToOneTargetCreature("up to one target creature you control", effects.YouControl()),
					effects.TargetCreature("target creature you don't control", effects.OpponentControls()),
				)),
		},
	})
	effects.RegisterSpecializeFamily("5d65ba1a-3943-4462-9874-62a1afd45bcd", gutFanaticalPriestessForms, map[string]string{
		"W": "Gut, Zealous Fanatic",
		"U": "Gut, Devious Fanatic",
		"B": "Gut, Brutal Fanatic",
		"R": "Gut, Furious Fanatic",
		"G": "Gut, Bestial Fanatic",
	})
}

// gutFanaticalPriestessForms are the five specialized Guts as the dump
// prints them (TestSpecializeFamiliesMatchTheDump).
const gutFanaticalPriestessForms = `[
		{
			"id": "be529434-df25-45e5-8134-7cb2c449bd8f",
			"oracle_id": "94f849a3-39c8-4e9a-b359-cdeea1bf7ee2",
			"name": "Gut, Bestial Fanatic",
			"layout": "normal",
			"type_line": "Legendary Creature — Goblin Shaman",
			"mana_cost": "{4}{R}{R}{G}",
			"cmc": 7.0,
			"colors": [
				"G",
				"R"
			],
			"color_identity": [
				"G",
				"R"
			],
			"oracle_text": "When this creature specializes, create a token that's a copy of a creature card exiled with this creature, except it's 5/5 and has trample and haste. Sacrifice it at the beginning of your next end step.",
			"power": "5",
			"toughness": "4"
		},
		{
			"id": "e6c9922d-3625-430f-a529-d0a3fc51f3c5",
			"oracle_id": "8754f970-30a6-416a-917e-ee61e2e3616d",
			"name": "Gut, Brutal Fanatic",
			"layout": "normal",
			"type_line": "Legendary Creature — Goblin Shaman",
			"mana_cost": "{4}{B}{R}{R}",
			"cmc": 7.0,
			"colors": [
				"B",
				"R"
			],
			"color_identity": [
				"B",
				"R"
			],
			"oracle_text": "When this creature specializes, create a token that's a copy of a creature card exiled with this creature, except it's 4/4 and has menace and haste. Sacrifice it at the beginning of your next end step.",
			"power": "5",
			"toughness": "4"
		},
		{
			"id": "a013239e-c3cf-478c-b60e-4c64b810a7d9",
			"oracle_id": "3ed78e19-d512-4fca-83e9-ae68c5a28c07",
			"name": "Gut, Devious Fanatic",
			"layout": "normal",
			"type_line": "Legendary Creature — Goblin Shaman",
			"mana_cost": "{4}{U}{R}{R}",
			"cmc": 7.0,
			"colors": [
				"R",
				"U"
			],
			"color_identity": [
				"R",
				"U"
			],
			"oracle_text": "When this creature specializes, create a token that's a copy of a creature card exiled with this creature, except it's 3/3 and has flying and haste. Sacrifice it at the beginning of your next end step.",
			"power": "5",
			"toughness": "4"
		},
		{
			"id": "e364a80b-1ea7-4021-b647-be86eb181c10",
			"oracle_id": "726f5183-70f4-48d1-b34b-bd0b98ce4233",
			"name": "Gut, Furious Fanatic",
			"layout": "normal",
			"type_line": "Legendary Creature — Goblin Shaman",
			"mana_cost": "{4}{R}{R}{R}",
			"cmc": 7.0,
			"colors": [
				"R"
			],
			"color_identity": [
				"R"
			],
			"oracle_text": "When this creature specializes, create a token that's a copy of a creature card exiled with this creature, except it has double strike and haste. Sacrifice it at the beginning of your next end step.",
			"power": "5",
			"toughness": "4"
		},
		{
			"id": "40356753-eb95-4310-b778-5eceb9810b0b",
			"oracle_id": "7e6630bc-5859-417c-b469-816c57d360ee",
			"name": "Gut, Zealous Fanatic",
			"layout": "normal",
			"type_line": "Legendary Creature — Goblin Shaman",
			"mana_cost": "{4}{R}{R}{W}",
			"cmc": 7.0,
			"colors": [
				"R",
				"W"
			],
			"color_identity": [
				"R",
				"W"
			],
			"oracle_text": "When this creature specializes, create two tokens that are copies of a creature card exiled with this creature, except they're 2/2 and have haste. Sacrifice them at the beginning of your next end step.",
			"power": "5",
			"toughness": "4"
		}
	]`
